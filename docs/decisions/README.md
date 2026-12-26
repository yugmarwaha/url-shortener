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
| [0013](0013-api-shape.md) | JSON API shape |
| [0014](0014-url-validation.md) | URL validation |
| [0015](0015-rate-limit-numbers.md) | Rate limit numbers |
| [0016](0016-testing.md) | Test-first encoder, real containers in tests |
| [0017](0017-connection-pool.md) | Postgres connection pool of 20 |
| [0018](0018-config.md) | Config from environment variables |
| [0019](0019-encoder-parameters.md) | Encoder parameters |
| [0020](0020-migrate-on-startup.md) | Apply migrations when the app starts |
| [0021](0021-fake-store-in-service-tests.md) | In-memory store only in service unit tests |
| [0022](0022-metric-labels-and-buckets.md) | Metric labels, buckets, and registry |
| [0023](0023-load-test-design.md) | Load test design |
| [0024](0024-sub-millisecond-buckets.md) | Add sub-millisecond histogram buckets |
| [0025](0025-cache-implementation.md) | Cache implementation details |
| [0026](0026-rate-limiter-implementation.md) | Rate limiter implementation details |
| [0027](0027-local-limit.md) | Bound requests during Redis outages |
| [0028](0028-replicas.md) | Check new IDs across replicas |
| [0029](0029-redis-timeouts.md) | Pause Redis calls after transport failures |
| [0030](0030-fill.md) | Coalesce cache fills across replicas |
| [0031](0031-hot-links.md) | Cache immutable destinations in memory |
