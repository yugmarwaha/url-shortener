# internal

The service's packages. Go does not let code outside this module import them.

| Package | Job | Imports |
|---|---|---|
| `shortcode` | Turns IDs into codes and back | nothing in this repo |
| `store` | Reads and writes the `links` table | nothing in this repo |
| `shortener` | Validates URLs, connects storage to codes, decides when to use the cache | `shortcode`, `store` |
| `cache` | Redis implementation of `shortener.Cache` | `shortener` |
| `httpapi` | HTTP handlers | `shortener` |
| `ratelimit` | Token bucket per IP in Redis | nothing in this repo |
| `metrics` | Prometheus metrics for HTTP, queries, and the pool | nothing in this repo |
| `testdb` | Starts Postgres and Redis for tests | `migrations` |

Each package has its own `README.md`.
