# cmd/server

The program that runs the service. `main.go` wires the server. `breaker.go` pauses Redis traffic after a transport failure. `breaker_test.go` checks misses, failures and recovery.

On start, `run` does these steps in order:

1. Reads config from environment variables. It exits if `DATABASE_URL`, `REDIS_URL`, or `SHORTCODE_KEY` is missing, or if `RATE_LIMIT_ALLOWLIST` does not parse.
2. Builds the `shortcode.Encoder` from `SHORTCODE_KEY`.
3. Applies migrations with `migrations.Up`.
4. Creates `metrics.Metrics`, sets its query tracer on the pool config, opens a Postgres pool of at most 20 connections (ADR 0017), and registers the pool gauges.
5. Opens a Redis client with 20 ms dial, pool, read and write timeouts and one dial attempt (ADR 0029). Builds the `shortener.Service` with the Redis cache and the metrics observer, reads the largest link ID, and starts a goroutine that rereads it every second.
6. Builds the rate limiter from `rateLimits` (ADR 0015) and the allowlist. Registers `GET /health`, `GET /metrics`, and the link routes from `httpapi.Routes`, with the limiter on the link routes. The metrics middleware wraps every route.
7. Serves on `ADDR` until it gets SIGINT or SIGTERM. It then stops taking requests and gives in-flight requests 10 seconds to finish.

`GET /health` pings Postgres and Redis. It returns 200 if both answer within 2 seconds and 503 otherwise.


The limiter uses per-process buckets when Redis fails (ADR 0027).

The server enables `WithReplicas` (ADR 0028). Give each process a distinct listen address and the same primary, Redis database, key and public base URL. Budget 20 pool connections per process. The limiter uses the TCP peer, so a shared reverse proxy pools its clients into one quota.

`WithHotCache` keeps up to 32,768 immutable destinations per process for one minute (ADR 0031).
