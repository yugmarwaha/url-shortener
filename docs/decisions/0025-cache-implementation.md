# 0025: Cache implementation details

Status: Accepted

## Context

ADR 0008 chose cache-aside with negative caching and `singleflight`, and ADR 0009 chose to fall back to Postgres when Redis fails. Building it raised four more questions: where the cache logic lives, how the service learns the largest ID, how fast a dead Redis must fail, and what `singleflight` does when the first caller gives up.

## Decision

- The cache logic lives in `shortener.Resolve`. `shortener` defines a `Cache` interface, and `internal/cache` implements it with Redis. `httpapi` does not change.
- Redis keys are `link:<id>`. A cached miss stores `-`, which no real URL can equal, because every stored URL starts with `http`.
- The service keeps the largest link ID in memory. It reads it from Postgres at startup and every second, and raises it after each create. IDs above it return 404 without touching Redis or Postgres, and that answer is not cached.
- The Redis client uses a 250 ms dial timeout, 100 ms read and write timeouts, and no retries.
- The `singleflight` lookup runs with its own 2-second timeout, detached from the request that started it.

## Alternatives

- Put caching in a decorator around `store.Store`. That keeps `shortener` smaller, but the max-ID check and negative caching are rules about what a code means, so they belong in the service.
- Cache above-max IDs as not found. A link created on another instance in the last second would then return 404 for 60 seconds.
- go-redis defaults: 5 s dial timeout, 3 s read timeout, 3 retries. A dead Redis would add seconds to every request before the fallback.
- Run the shared lookup with the first caller's context. If that caller disconnects, every request waiting on the same ID fails with it.

## Consequences

A random-code scan costs one decode and one integer compare per request. A dead Redis adds at most about 100 ms to a request, and usually much less, because a stopped container refuses connections at once. A new link created on another instance can 404 for up to 1 second. With one instance, as in this project, a create raises the max ID immediately.
