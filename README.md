# URL shortener

A URL shortener in Go, backed by Postgres and a Redis cache, built to handle 5,000 requests per second with p99 redirect latency under 50 ms (ADR 0002). It is a learning project about caching, ID generation, and capacity math.

`POST /shorten` turns a long URL into a 7-character code. `GET /{code}` sends the browser to the long URL with a 302 redirect.

## Status

| Milestone | State |
|---|---|
| 1. Skeleton: Go module, Compose with Postgres and Redis, `/health` | Done |
| 2. Short-code encoder, built test-first | Done |
| 3. Migration, create, and redirect, with no cache | Done |
| 4. Prometheus metrics and a Grafana dashboard | Done |
| 5. Baseline load test without the cache | Done |
| 6. Redis cache: cache-aside, negative caching, singleflight | Done |
| 7. Rate limiting | Done |
| 8. Final load tests: 5 minutes at 5,000 req/s, and Redis stopped | Done |

The [local audit](loadtest/results/README.md) includes raw measurements. Notion preserves the historical runs.

## Run it

You need OrbStack (or Docker), Go 1.27, and OpenSSL.

1. Create your config file and generate a key:

	```bash
	cp .env.example .env
	sed -i '' "s/^SHORTCODE_KEY=$/SHORTCODE_KEY=$(openssl rand -hex 32)/" .env
	```

2. Start the app, Postgres, Redis, Prometheus, and Grafana:

	```bash
	docker compose up -d --build --wait
	```

3. Shorten a link:

	```bash
	curl -s -X POST localhost:8080/shorten -d '{"url": "https://example.com"}'
	```

	You see a response like `{"code":"D8DcGbY","short_url":"http://localhost:8080/D8DcGbY"}`.

4. Open the `short_url` in a browser. It redirects to `https://example.com`.

5. Open the dashboard at http://localhost:3000. No login is needed. Prometheus is at http://localhost:9090.

Compose publishes Postgres on host port 5433, not 5432, because a local Postgres often holds 5432.

To stop everything, run `docker compose down`. To also delete the stored links, run `docker compose down -v`.

## Load test it

See `loadtest/README.md`. You need k6.

## Test it

```bash
go test ./...
```

The integration tests start their own Postgres containers, so OrbStack must be running.

## API

| Request | Success | Errors |
|---|---|---|
| `POST /shorten` with body `{"url": "..."}` | `201 {"code", "short_url"}` | `400` for invalid JSON, an invalid URL, or a body over 4 KB. `429` above 10 per minute per IP, bursts of 20. |
| `GET /{code}` | `302` with `Location` set to the long URL | `404` for an unknown or malformed code. `429` above 100 per second per IP, bursts of 200. |
| `GET /health` | `200 {"postgres": "ok", "redis": "ok"}` | `503` with the failing dependency's error |
| `GET /metrics` | `200` with metrics in Prometheus text format | None |

Every error body is `{"error": "..."}`. A `429` also has a `Retry-After` header in seconds.

## Config

The app reads these environment variables. Compose sets `DATABASE_URL` and `REDIS_URL` itself and reads the rest from `.env`.

| Variable | Required | Default | Meaning |
|---|---|---|---|
| `SHORTCODE_KEY` | Yes | None | Secret that scrambles IDs into codes. At least 16 bytes. Never change it once links exist. |
| `DATABASE_URL` | Yes | None | Postgres connection URL |
| `REDIS_URL` | Yes | None | Redis connection URL |
| `BASE_URL` | No | `http://localhost:8080` | Start of every short link |
| `ADDR` | No | `:8080` | Address the server listens on |
| `RATE_LIMIT_ALLOWLIST` | No | Empty | Comma-separated IPs and CIDR ranges that skip rate limiting |

## Repository layout

Each folder has its own `README.md` that lists its files and what they do.

| Path | Contents |
|---|---|
| `cmd/server/` | `main.go`: reads config, applies migrations, wires the packages, starts the server |
| `cmd/seed/` | Inserts test links for load tests and writes their codes |
| `internal/shortcode/` | Turns IDs into codes and back |
| `internal/shortener/` | Validates URLs and connects storage to codes |
| `internal/store/` | Reads and writes the `links` table |
| `internal/httpapi/` | HTTP handlers for `/shorten` and `/{code}` |
| `internal/cache/` | Redis cache for resolved links |
| `internal/ratelimit/` | Token bucket rate limiter per IP, in Redis |
| `internal/metrics/` | Prometheus metrics: HTTP traffic, query time, pool usage |
| `internal/testdb/` | Starts a real Postgres container for tests |
| `migrations/` | Numbered SQL files that define the schema |
| `deploy/` | Prometheus config and the Grafana dashboard |
| `loadtest/` | k6 load-test scripts |
| `docs/decisions/` | ADRs: one file per design decision |
| `docs/GLOSSARY.md` | Every technical term, in plain words |
| `.claude/` | Rules and skills for Claude Code |

A redirect travels through the packages in this order: `ratelimit` checks the client IP, `httpapi` receives the request, and `shortener` decodes the code with `shortcode`. `shortener` rechecks higher IDs against Postgres. It looks for known IDs in memory, then Redis, then Postgres.

During Redis outages the server applies each rate limit per process. Peers can share a bucket (ADR 0027).

For multiple instances, see [server setup](cmd/server/README.md) and [replica tests](loadtest/README.md).

[Failure runbook](deploy/RUNBOOK.md) covers the five local Prometheus alerts.
