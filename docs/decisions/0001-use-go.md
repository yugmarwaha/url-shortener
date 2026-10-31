# 0001: Use Go

Status: Accepted

## Context

The project studies caching, ID generation and capacity. The runtime should not be the bottleneck, so load tests expose Postgres and Redis behavior. The author has not used Go before.

## Decision

Write the service in Go with `net/http`, `pgx` and `go-redis`.

## Alternatives

- Python/FastAPI: familiar to more people, but the GIL means 5k req/s needs several worker processes and tuning.
- Node/Fastify: fast enough, but a single event loop is easy to block.

## Consequences

One Go process serves 5k req/s with headroom. The author learns enough Go to explain the main files in an interview.
