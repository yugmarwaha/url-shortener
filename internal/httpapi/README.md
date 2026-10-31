# internal/httpapi

Turns HTTP requests into `shortener.Service` calls (ADR 0013).

## Routes

| Route | Handler | Responses |
|---|---|---|
| `POST /shorten` | `shorten` | `201` with the `Link` as JSON. `400` for invalid JSON, an invalid URL, or a body over 4 KB. `500` for other errors. |
| `GET /{code}` | `redirect` | `302` to the long URL (ADR 0004). `404` for an unknown or malformed code. `500` for other errors. |

Every error response is `{"error": "..."}`. `Routes(mux, svc, limit)` registers both routes. It wraps each one with `limit(RouteShorten, ...)` or `limit(RouteRedirect, ...)`, so the rate limiter can return `429` before the handler runs. A nil `limit` wraps nothing. `GET /health` and `GET /metrics` live in `cmd/server`.

## Tests

`httpapi_test.go` is the end-to-end test. It runs a real HTTP server against a real Postgres container, shortens a URL, follows the redirect, and checks each error response.
