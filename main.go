package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-resty/resty/v2"
)

//go:embed templates/*
var templateFS embed.FS

// Coin represents cryptocurrency data
type Coin struct {
	ID              string  `json:"id"`
	Symbol          string  `json:"symbol"`
	Name            string  `json:"name"`
	Image           string  `json:"image"`
	CurrentPrice    float64 `json:"current_price"`
	PriceChange24h  float64 `json:"price_change_percentage_24h"`
	MarketCap       float64 `json:"market_cap"`
	Volume          float64 `json:"total_volume"`
	High24h         float64 `json:"high_24h"`
	Low24h          float64 `json:"low_24h"`
	LastUpdated     string  `json:"last_updated"`
}

// SSEClient represents connected client
type SSEClient struct {
	ID     string
	Writer http.ResponseWriter
	Done   chan struct{}
}

// Hub manages SSE connections
type Hub struct {
	clients    map[string]*SSEClient
	register   chan *SSEClient
	unregister chan string
	broadcast  chan []Coin
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*SSEClient),
		register:   make(chan *SSEClient),
		unregister: make(chan string),
		broadcast:  make(chan []Coin),
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()
			log.Printf("📡 Client connected: %s (total: %d)", client.ID, len(h.clients))
		case id := <-h.unregister:
			h.mu.Lock()
			if client, ok := h.clients[id]; ok {
				close(client.Done)
				delete(h.clients, id)
			}
			h.mu.Unlock()
			log.Printf("📡 Client disconnected: %s (total: %d)", id, len(h.clients))
		case coins := <-h.broadcast:
			h.mu.RLock()
			data, _ := json.Marshal(coins)
			for _, client := range h.clients {
				fmt.Fprintf(client.Writer, "data: %s\n\n", data)
				if f, ok := client.Writer.(http.Flusher); ok {
					f.Flush()
				}
			}
			h.mu.RUnlock()
		}
	}
}

// CryptoFetcher handles API calls
type CryptoFetcher struct {
	client *resty.Client
	coins  []Coin
	mu     sync.RWMutex
}

func NewCryptoFetcher() *CryptoFetcher {
	client := resty.New().
		SetTimeout(10 * time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(2 * time.Second)

	return &CryptoFetcher{
		client: client,
		coins:  []Coin{},
	}
}

func (cf *CryptoFetcher) Fetch() ([]Coin, error) {
	var coins []Coin

	resp, err := cf.client.R().
		SetQueryParams(map[string]string{
			"vs_currency":                "usd",
			"ids":                        "bitcoin,ethereum,solana,cardano,polkadot,avalanche-2,chainlink,polygon",
			"order":                      "market_cap_desc",
			"sparkline":                  "false",
			"price_change_percentage":    "24h",
		}).
		SetResult(&coins).
		Get("https://api.coingecko.com/api/v3/coins/markets")

	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode())
	}

	cf.mu.Lock()
	cf.coins = coins
	cf.mu.Unlock()

	return coins, nil
}

func (cf *CryptoFetcher) GetCached() []Coin {
	cf.mu.RLock()
	defer cf.mu.RUnlock()
	return cf.coins
}

// Server holds all dependencies
type Server struct {
	hub     *Hub
	fetcher *CryptoFetcher
	tmpl    *template.Template
}

func NewServer() (*Server, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("template parsing failed: %w", err)
	}

	return &Server{
		hub:     NewHub(),
		fetcher: NewCryptoFetcher(),
		tmpl:    tmpl,
	}, nil
}

func (s *Server) HandleIndex(w http.ResponseWriter, r *http.Request) {
	coins := s.fetcher.GetCached()
	
	data := struct {
		Coins     []Coin
		UpdatedAt string
	}{
		Coins:     coins,
		UpdatedAt: time.Now().Format("15:04:05"),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (s *Server) HandleSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	clientID := fmt.Sprintf("%d", time.Now().UnixNano())
	client := &SSEClient{
		ID:     clientID,
		Writer: w,
		Done:   make(chan struct{}),
	}

	s.hub.register <- client

	// Send initial data
	if coins := s.fetcher.GetCached(); len(coins) > 0 {
		data, _ := json.Marshal(coins)
		fmt.Fprintf(w, "data: %s\n\n", data)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}

	// Keep connection alive
	select {
	case <-r.Context().Done():
		s.hub.unregister <- clientID
	case <-client.Done:
	}
}

func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"clients": len(s.hub.clients),
		"time":    time.Now().Format(time.RFC3339),
	})
}

func (s *Server) StartPriceFetcher(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	// Initial fetch
	if coins, err := s.fetcher.Fetch(); err != nil {
		log.Printf("⚠️  Initial fetch failed: %v", err)
	} else {
		log.Printf("✅ Fetched %d coins", len(coins))
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			coins, err := s.fetcher.Fetch()
			if err != nil {
				log.Printf("⚠️  Fetch error: %v", err)
				continue
			}
			log.Printf("🔄 Updated %d coins, broadcasting to %d clients", len(coins), len(s.hub.clients))
			s.hub.broadcast <- coins
		}
	}
}

func main() {
	server, err := NewServer()
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start background workers
	go server.hub.Run(ctx)
	go server.StartPriceFetcher(ctx)

	// Setup router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	r.Get("/", server.HandleIndex)
	r.Get("/events", server.HandleSSE)
	r.Get("/health", server.HandleHealth)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Crypto Pulse running on http://localhost:%s", port)
	log.Printf("📊 Tracking BTC, ETH, SOL, ADA, DOT, AVAX, LINK, MATIC")
	
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
