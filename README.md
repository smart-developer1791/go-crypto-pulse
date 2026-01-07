# 📈 Crypto Pulse

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![SSE](https://img.shields.io/badge/SSE-Real--time-orange?style=for-the-badge)
![Tailwind](https://img.shields.io/badge/Tailwind-CSS-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![CoinGecko](https://img.shields.io/badge/CoinGecko-API-8DC63F?style=for-the-badge)
![Render](https://img.shields.io/badge/Render-Deployed-46E3B7?style=for-the-badge&logo=render&logoColor=white)

Real-time cryptocurrency price dashboard built with Go, Server-Sent Events (SSE), and Tailwind CSS. Tracks live prices from CoinGecko API with beautiful animated updates.

---

## ✨ Features

- 🔴 **Live SSE streaming** — Real-time price updates every 15 seconds
- 💰 **8 Major Coins** — BTC, ETH, SOL, ADA, DOT, AVAX, LINK, MATIC
- 🎨 **Beautiful UI** — Dark theme with Tailwind CSS
- ⚡ **Flash animations** — Green/red flashes on price changes
- 📊 **24h Statistics** — Price change, high, low values
- 🔌 **Auto-reconnect** — Automatic SSE reconnection on disconnect
- 🚀 **Zero config** — Works out of the box

---

## 🛠 Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go 1.21+ |
| Router | Chi v5 |
| HTTP Client | Resty v2 |
| Real-time | Server-Sent Events |
| Frontend | Tailwind CSS (CDN) |
| Data Source | CoinGecko API |

---

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-crypto-pulse
cd go-crypto-pulse
```

Initialize dependencies and run:

```bash
go mod tidy
go run .
```

Open browser:

```text
http://localhost:8080
```

---

## 📁 Project Structure

```text
go-crypto-pulse/
├── main.go           # Application entry point
├── templates/
│   └── index.html    # Dashboard UI template
├── go.mod            # Go module definition
├── render.yaml       # Render deployment config
└── .gitignore
└── README.md
```

---

## 🔌 API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Dashboard UI |
| `/events` | GET | SSE stream for live updates |
| `/health` | GET | Health check endpoint |

---

## ⚙️ Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |

---

## 📡 SSE Event Format

```json
{
  "id": "bitcoin",
  "symbol": "btc",
  "name": "Bitcoin",
  "current_price": 67234.00,
  "price_change_percentage_24h": 2.45,
  "high_24h": 68000.00,
  "low_24h": 65000.00
}
```

---

## 🔧 Dashboard

The dashboard shows:

- Real-time cryptocurrency cards
- Price with flash animation on change
- 24h percentage change (green/red)
- High/Low prices
- Connection status indicator
- Update counter

---

## 📦 Dependencies

```text
github.com/go-chi/chi/v5     — Lightweight router
github.com/go-resty/resty/v2 — Elegant HTTP client
```

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
