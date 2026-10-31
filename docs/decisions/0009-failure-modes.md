# 0009: Fall back to Postgres; rate limiter fails open

Status: Accepted

## Context

Redis serves both the cache and the rate limiter. It will fail at some point.

## Decision

- Cache unavailable: serve from Postgres.
- Rate limiter unavailable: allow the request (fail open).
- Log an error and count it in metrics each time.

## Alternatives

- Fail closed: blocks every request, turning a cache outage into a full outage.

## Consequences

The service stays up without Redis, but slower and without abuse protection. A load test with Redis stopped will show whether Postgres alone survives.
