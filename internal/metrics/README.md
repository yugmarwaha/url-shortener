# internal/metrics

Records numbers about the running service for Prometheus (ADR 0012, ADR 0022). Each `Metrics` value owns its own registry, so tests never share counters.

## API

| Name | What it does |
|---|---|
| `New()` | Returns `Metrics` with the HTTP and Postgres collectors plus Go runtime and process collectors. |
| `(*Metrics).Handler()` | Serves `/metrics` in Prometheus text format. |
| `(*Metrics).Middleware(next)` | Counts and times every request that passes through `next`. |
| `(*Metrics).QueryTracer()` | A pgx tracer that times every Postgres query. Set it on the pool config before the pool opens. |
| `(*Metrics).RegisterPool(pool)` | Reports the pool's connection counts on every scrape. |
| `(*Metrics).CacheResult(result)` | Counts one redirect lookup outcome. Pass it to `shortener.WithCacheObserver`. |
| `(*Metrics).RateLimitDecision(route, result)` | Counts one rate limiter decision. Pass it to `ratelimit.New`. |

## Metrics

| Name | Type | Labels | Meaning |
|---|---|---|---|
| `http_requests_total` | counter | `route`, `method`, `status` | Requests handled |
| `http_request_duration_seconds` | histogram | `route`, `method` | Request latency |
| `db_query_duration_seconds` | histogram | `op` | Postgres query latency. `op` is the first SQL word, such as `select`. |
| `db_pool_acquired_conns` | gauge | none | Connections in use |
| `db_pool_idle_conns` | gauge | none | Open connections waiting for work |
| `db_pool_max_conns` | gauge | none | Pool size limit |
| `db_pool_empty_acquire_total` | counter | none | Times a request waited because no idle connection was ready |
| `rate_limit_decisions_total` | counter | `route`, `result` | Limiter decisions: `allowed`, `limited`, `allowlisted`, `fallback_allowed`, `fallback_limited`, or `error` |
| `cache_requests_total` | counter | `result` | Redirect lookups by outcome: `local_hit`, `hit`, `negative_hit`, `miss`, `error`, or `above_max_id` |

`route` is the mux pattern, such as `GET /{code}`, or `unmatched` if no route matched. It is never the raw path.

Histograms use these bucket bounds in seconds: 0.0001, 0.00025, 0.0005, 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, and 2.5.

## Tests

`metrics_test.go` checks that three different codes land in one `GET /{code}` series, that unmatched requests get `route="unmatched"`, and that `/metrics` serves the expected names.

The middleware groups nonstandard HTTP methods under `OTHER`. `TestMethodCardinality` verifies that custom methods share one series.
