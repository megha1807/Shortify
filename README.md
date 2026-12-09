# Shortify

[![CI](https://github.com/megha1807/Shortify/actions/workflows/ci.yml/badge.svg)](https://github.com/megha1807/Shortify/actions/workflows/ci.yml)

A URL shortener and click analytics application built with **Go (Gin)**, **PostgreSQL (`pgx`)**, and **React (Vite)**.

Shortify generates short links with optional custom aliases and expiration times, serves `302` redirects backed by an in-process TTL cache, enforces per-IP fixed-window rate limits, and records click telemetry asynchronously via a buffered channel and worker pool.

---

## Screenshots

**Home — Shorten & recent links**

![Shortify home](docs/home.png)

**Per-link analytics (`/l/:code`)**

![Shortify analytics](docs/analytics.png)

---

## Features

- **Link Shortening & Aliases**: Generates 7-character base62 short codes (`crypto/rand`) or accepts custom aliases (`3–32` characters, `[a-zA-Z0-9_-]`) with reserved-route protection (`api`, `health`, `admin`) and loop prevention.
- **Optional Expiry**: Configurable expiration in hours (`1–8760`); expired links return `410 Gone` and are never served past their expiry from cache.
- **Fast `302` Redirects**: Uses `302 Found` with `Cache-Control: no-store` so browsers don't cache redirects and every click reaches the server.
- **In-Process TTL Cache**: Thread-safe, bounded-size in-memory cache (`X-Cache: HIT` / `MISS` response headers) on the redirect path.
- **Per-IP Rate Limiting**: In-memory fixed-window rate limiter with `X-RateLimit-Limit`, `X-RateLimit-Remaining`, and `Retry-After` headers across link creation (`10/min`), API reads (`60/min`), and redirects (`120/min`).
- **Async Click Analytics**: Redirect handlers enqueue events to a buffered Go channel (`1000` capacity) drained by background workers (`2` workers) so redirects never block on database writes.
- **Privacy-Aware Visitor Tracking**: Computes unique visitors from salted SHA-256 IP hashes (`IP_HASH_SALT`) without storing raw IP addresses, alongside referrer host, device class, browser, and daily UTC click counts.
- **React UI**:
  - Focused single-input link shortener with collapsible alias and expiration options.
  - Persistent **Your links** list in `localStorage` hydrated with live click counts.
  - Dedicated per-link analytics view (`/l/:code`) with `7d` / `30d` / `90d` windows, interactive daily bar chart, and referrer/device/browser breakdowns.
  - Downloadable PNG QR codes and clipboard copy notifications.

---

## Architecture

```text
Client / Browser
   │
   ├──► Vite Dev Server (:5173) ──(/api, /health)──┐
   │                                               ▼
   └──► Redirects (/:code) ──────────────────► Go / Gin API (:8080)
                                                 │
                              ┌──────────────────┼──────────────────┐
                              ▼                  ▼                  ▼
                      In-Memory Rate      In-Memory TTL       Buffered Channel
                         Limiter              Cache            (1000 events)
                                                 │                  │
                                                 ▼                  ▼
                                          PostgreSQL ◄──── 2 Analytics Workers
                                       (links, clicks)
```

---

## Project Structure

```text
Shortify/
├── .github/workflows/ci.yml         # Go test/vet/build + Vite build CI
├── .gitignore
├── README.md
├── docs/
│   ├── analytics.png                # Per-link analytics view screenshot
│   └── home.png                     # Home UI screenshot
├── backend/
│   ├── .env.example                 # Sample environment configuration
│   ├── go.mod
│   ├── go.sum
│   ├── cmd/api/
│   │   └── main.go                  # Server wiring, routes, graceful shutdown
│   └── internal/
│       ├── analytics/
│       │   ├── recorder.go          # Buffered channel + worker pool click writer
│       │   ├── useragent.go         # Dependency-free device & browser parser
│       │   └── useragent_test.go
│       ├── cache/
│       │   ├── cache.go             # Concurrent bounded in-memory TTL cache
│       │   └── cache_test.go
│       ├── config/
│       │   └── config.go            # Environment configuration loader
│       ├── database/
│       │   └── database.go          # pgxpool connection & schema migrations
│       ├── handlers/
│       │   ├── helpers.go           # Service error to HTTP status mapping
│       │   ├── link.go              # Create, Get, and Analytics handlers
│       │   └── redirect.go          # 302 redirect & async event dispatch
│       ├── middleware/
│       │   ├── ratelimit.go         # Fixed-window per-IP rate limiter + cleanup
│       │   └── ratelimit_test.go
│       ├── models/
│       │   └── models.go            # Domain & JSON response structs
│       ├── repository/
│       │   ├── click_repo.go        # Click recording & aggregation queries
│       │   ├── errors.go            # Sentinel repository errors
│       │   └── link_repo.go         # Link persistence queries
│       ├── services/
│       │   └── link_service.go      # Validation, cache resolution, analytics
│       └── shortcode/
│           ├── shortcode.go         # Base62 generator & alias validator
│           └── shortcode_test.go
└── frontend/
    ├── index.html
    ├── package.json
    ├── vite.config.js               # Proxies /api and /health to :8080
    └── src/
        ├── App.jsx                  # Client routing (/, /l/:code), health badge, toast
        ├── api.js                   # Fetch wrapper for backend endpoints
        ├── index.css                # Styling & loading skeletons
        ├── main.jsx
        └── components/
            ├── Analytics.jsx        # Per-link analytics view (/l/:code)
            ├── CreateLinkForm.jsx   # Hero URL input + collapsible options
            ├── QrModal.jsx          # QR code modal with PNG download
            └── RecentLinks.jsx      # Saved links list with live click counts
```

---

## Getting Started

### Prerequisites

- **Go** `1.22+` (module targets `go 1.27.4`)
- **Node.js** `20+` and `npm`
- **PostgreSQL** `16+`

### 1. Set Up PostgreSQL

Create the `shortify` user and database (tables `links` and `clicks` are migrated automatically on backend startup):

```sql
CREATE USER shortify WITH PASSWORD 'shortify';
CREATE DATABASE shortify OWNER shortify;
```

### 2. Start the Backend

```bash
cd backend
go mod tidy
go run ./cmd/api
```

The API listens on `http://localhost:8080` by default.

### 3. Start the Frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api/*` and `/health` requests to `http://localhost:8080`.

---

## Running Tests & Builds

```bash
# Backend static analysis, unit tests, and build
cd backend
go vet ./...
go test -v ./...
go build ./...

# Frontend production build
cd frontend
npm run build
```

---

## API Reference

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Service health check |
| `POST` | `/api/v1/links` | Create a shortened URL |
| `GET` | `/api/v1/links/:code` | Fetch link metadata and total clicks |
| `GET` | `/api/v1/links/:code/analytics?days=7` | Fetch click analytics (`days` clamped `1–90`) |
| `GET` | `/:code` | `302 Found` redirect to destination URL |

### Create a Link

```bash
curl -X POST http://localhost:8080/api/v1/links \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/some/very/long/path","alias":"example","expires_in_hours":24}'
```

Response (`201 Created`):

```json
{
  "code": "example",
  "short_url": "http://localhost:8080/example",
  "original_url": "https://example.com/some/very/long/path",
  "click_count": 0,
  "expires_at": "2026-12-10T11:00:00Z",
  "created_at": "2026-12-09T11:00:00Z"
}
```

### Link Analytics

```bash
curl "http://localhost:8080/api/v1/links/example/analytics?days=7"
```

Response (`200 OK`):

```json
{
  "code": "example",
  "window_days": 7,
  "total_clicks": 2,
  "clicks_in_window": 2,
  "unique_visitors": 1,
  "clicks_per_day": [
    { "date": "2026-12-09", "count": 2 }
  ],
  "top_referrers": [{ "name": "Direct / unknown", "count": 2 }],
  "devices": [{ "name": "Desktop", "count": 2 }],
  "browsers": [{ "name": "Chrome", "count": 2 }]
}
```

---

## Configuration

All settings are configured via environment variables (see [`backend/.env.example`](backend/.env.example)) with defaults in [`backend/internal/config/config.go`](backend/internal/config/config.go):

| Variable | Default | Description |
| :--- | :--- | :--- |
| `PORT` | `8080` | HTTP server port |
| `DATABASE_URL` | `postgres://shortify:shortify@localhost:5432/shortify?sslmode=disable` | PostgreSQL connection string |
| `BASE_URL` | `http://localhost:8080` | Public base URL used in `short_url` |
| `IP_HASH_SALT` | `dev-salt-change-me` | Salt for hashing visitor IP addresses |
| `CACHE_TTL_SECONDS` | `3600` | Default cache TTL for resolved links |
| `CACHE_MAX_ENTRIES` | `10000` | Maximum entries in the in-memory link cache |
| `CREATE_LIMIT_PER_MIN` | `10` | Max link creations per IP per minute |
| `API_LIMIT_PER_MIN` | `60` | Max API read requests per IP per minute |
| `REDIRECT_LIMIT_PER_MIN` | `120` | Max redirects per IP per minute |

---

## Architecture Trade-offs

Shortify intentionally uses an **in-process bounded TTL cache** and **in-memory fixed-window rate limiter** to keep local setup dependency-free (Go + PostgreSQL only).

- **Pros**: Zero external cache/broker dependencies, sub-millisecond lookups, and minimal operational overhead for single-instance deployments.
- **Trade-off**: Cache entries and rate-limit windows live inside the Go process, so they reset on restart and are not shared across multiple backend replicas. Scaling horizontally behind a load balancer is the point where swapping `internal/cache` and `internal/middleware` to Redis makes sense.
