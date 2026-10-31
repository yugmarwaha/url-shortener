# internal

The service's packages. Go does not let code outside this module import them.

| Package | Job | Imports |
|---|---|---|
| `shortcode` | Turns IDs into codes and back | nothing in this repo |
| `store` | Reads and writes the `links` table | nothing in this repo |
| `shortener` | Validates URLs and connects storage to codes | `shortcode`, `store` |
| `httpapi` | HTTP handlers | `shortener` |
| `metrics` | Prometheus metrics for HTTP, queries, and the pool | nothing in this repo |
| `testdb` | Starts Postgres for tests | `migrations` |

Each package has its own `README.md`.
