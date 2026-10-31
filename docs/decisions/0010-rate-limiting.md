# 0010: Token bucket per IP in Redis

Status: Accepted

## Context

`POST /shorten` writes to Postgres, so abuse there grows the database. Limits must hold across several app instances.

## Decision

- Token bucket per client IP, stored in Redis.
- A Lua script does check-and-decrement as one atomic step.
- Stricter limit on `POST /shorten` than on `GET /{code}`.
- An allowlist of IPs, set by environment variable, bypasses the limiter.

## Alternatives

- Fixed window: allows 2x bursts at window boundaries.
- Sliding window log: exact, but stores every timestamp.
- Sliding window counter: cheap and close, but no explicit burst allowance.

## Consequences

Short bursts pass, the average rate is capped. Exact limit numbers are set in a later ADR.
