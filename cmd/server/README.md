# cmd/server

The program that runs the service. `main.go` is the only file.

On start, `run` does these steps in order:

1. Reads config from environment variables. It exits if `DATABASE_URL`, `REDIS_URL`, or `SHORTCODE_KEY` is missing.
2. Builds the `shortcode.Encoder` from `SHORTCODE_KEY`.
3. Applies migrations with `migrations.Up`.
4. Creates `metrics.Metrics`, sets its query tracer on the pool config, opens a Postgres pool of at most 20 connections (ADR 0017), and registers the pool gauges.
5. Opens a Redis client.
6. Registers `GET /health`, `GET /metrics`, and the link routes from `httpapi.Routes`. The metrics middleware wraps every route.
7. Serves on `ADDR` until it gets SIGINT or SIGTERM. It then stops taking requests and gives in-flight requests 10 seconds to finish.

`GET /health` pings Postgres and Redis. It returns 200 if both answer within 2 seconds and 503 otherwise.

The Redis client is connected but not used for links yet. The cache arrives in milestone 6.
