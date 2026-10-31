# 0008: Cache-aside with negative caching and singleflight

Status: Accepted

## Context

Clicks follow a power law: a few links get most traffic. Links never change in v1, so cached entries cannot go stale.

## Decision

- Cache-aside: read Redis; on a miss, read Postgres and write Redis. TTL 24 hours.
- Redis runs with `maxmemory` and `allkeys-lru`.
- Reject decoded IDs above the current max ID without touching Postgres or Redis.
- Cache other misses as "not found" for 60 seconds (negative caching), to stop cache penetration.
- Wrap the Postgres lookup in `singleflight` so concurrent misses for one code run one query (stampede protection).

## Alternatives

- Write-through on create: fills the cache with links nobody clicks.

## Consequences

Redis holds only popular links. Random-code scans and viral links do not reach Postgres in bulk. `singleflight` works per app instance, which is enough at this scale.
