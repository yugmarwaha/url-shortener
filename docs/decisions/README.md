# Decisions

Each file records one design decision: the context, the choice, the alternatives, and the trade-off. Status is `Accepted` unless a later ADR replaces it.

| ADR | Decision |
|---|---|
| [0001](0001-use-go.md) | Use Go |
| [0002](0002-performance-target.md) | Target 5,000 req/s with a defined SLO |
| [0003](0003-short-code-generation.md) | Sequence + Feistel scramble + base62 codes |
| [0004](0004-302-redirects.md) | Redirect with 302 |
| [0005](0005-v1-scope.md) | v1 is create, redirect, rate limiting |
| [0006](0006-local-environment.md) | Docker Compose on OrbStack, k6 on the host |
| [0007](0007-schema.md) | Derive codes from IDs; migrations only |
| [0008](0008-caching.md) | Cache-aside with negative caching and singleflight |
| [0009](0009-failure-modes.md) | Fall back to Postgres; rate limiter fails open |
| [0010](0010-rate-limiting.md) | Token bucket per IP in Redis |
| [0011](0011-load-test-scenarios.md) | Separate capacity and abuse tests |
| [0012](0012-metrics.md) | Prometheus metrics and a Grafana dashboard |
