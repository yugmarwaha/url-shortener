# 0002: Target 5,000 req/s with a defined SLO

Status: Accepted

## Context

"Survives 10x traffic" needs numbers to pass or fail. URL shorteners are read-heavy.

## Decision

- Baseline: 500 req/s. Spike: 5,000 req/s.
- Read:write ratio 100:1, so the spike is 4,950 redirects/s and 50 creates/s.
- Pass: p99 redirect latency under 50 ms and under 0.1% 5xx errors, held for 5 minutes.

## Consequences

Every load test reports against these numbers. Postgres must handle only cache misses and 50 inserts/s; Redis carries the read load.
