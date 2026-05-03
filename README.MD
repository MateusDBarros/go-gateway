# go-api-gateway

A production-inspired API gateway built in Go, featuring JWT authentication, rate limiting, reverse proxying, and a round-robin load balancer with active health checking.

---

## Features

- **JWT Authentication** — HS256-signed tokens issued at `/login` and validated on protected routes
- **Rate Limiting** — Sliding window algorithm (5 requests/min per IP) with mutex-safe state
- **Reverse Proxy** — Forwards requests to backend services using `httputil.ReverseProxy`
- **Load Balancer** — Round-robin selection across a pool of backends, skipping unhealthy instances
- **Health Checking** — Backends are probed at startup and every 5 seconds; dead backends are automatically bypassed
- **Request Tracing** — Every request is assigned a unique `X-Request-Id` header
- **Structured Logging** — Method, path, status code, request ID, and duration logged per request
- **Middleware Chain** — Composable, ordered middleware stack applied per route

---

## Architecture

```
Client
  └── Request ID middleware       (assign X-Request-Id)
      └── Logging middleware      (log method, path, status, duration)
          └── Rate limit middleware  (sliding window, 5 req/min per IP)
              └── Auth middleware    (validate JWT — /api only)
                  └── Reverse proxy
                      └── Load balancer (round-robin)
                          ├── Backend 1
                          ├── Backend 2
                          └── Backend 3
```

**Route middleware matrix:**

| Route | Request ID | Logging | Rate Limit | Auth |
|-------|-----------|---------|------------|------|
| `GET /health` | ✓ | ✓ | | |
| `POST /login` | ✓ | ✓ | ✓ | |
| `GET /api` | ✓ | ✓ | ✓ | ✓ |

---

## Project Structure

```
go-api-gateway/
├── main.go               # Entry point, route registration, server setup
├── handlers.go           # HTTP handlers (health, login, API)
├── middleware.go         # Auth, rate limit, logging, request ID middleware
└── backend/
    ├── backend.go        # Backend struct with thread-safe alive state
    └── serverpool.go     # ServerPool with round-robin and health checking
```

---

## Getting Started

### Prerequisites

- Go 1.22+

### Installation

```bash
git clone https://github.com/your-username/go-api-gateway.git
cd go-api-gateway
go mod tidy
```

### Running the gateway

```bash
go run .
```

The gateway starts on `:8080`.

> **Note:** Backend URLs are currently configured in `main.go`. By default they point to `localhost:9001`, `localhost:9002`, and `localhost:9003`. Update these to match your actual backend services.

---

## Usage

### Get a token

```bash
curl -X POST http://localhost:8080/login
```

Response:
```json
{ "token": "<jwt>" }
```

### Call a protected route

```bash
curl -H "Authorization: Bearer <jwt>" http://localhost:8080/api
```

### Health check

```bash
curl http://localhost:8080/health
```

Response:
```json
{ "status": "ok" }
```

---

## Configuration

| Variable | Location | Description |
|----------|----------|-------------|
| `jwtKey` | `main.go` | JWT signing secret — **move to environment variable before deploying** |
| `limit` | `middleware.go` | Max requests per window (default: 5) |
| `windowTime` | `middleware.go` | Rate limit window duration (default: 1 minute) |
| Backend URLs | `main.go` | List of upstream backend addresses |

---

## Roadmap

- [ ] Load configuration from file or environment variables
- [ ] Prometheus metrics (request count, latency histograms)
- [ ] Structured JSON logging
- [ ] Circuit breaker for failing backends
- [ ] Retry logic with exponential backoff

---

## License

MIT