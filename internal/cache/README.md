# internal/cache

Redis implementation of `shortener.Cache` (ADR 0008, ADR 0025). It only reads and writes Redis. `shortener.Resolve` decides when to call it.

## API

| Name | What it does |
|---|---|
| `New(rdb)` | Returns a `Redis` cache that uses the client. |
| `(*Redis).Get(ctx, id)` | Returns the cached `shortener.CacheEntry`, or `shortener.ErrCacheMiss`. |
| `(*Redis).Set(ctx, id, longURL)` | Caches the URL for `LinkTTL` (24 hours). |
| `(*Redis).SetNotFound(ctx, id)` | Caches "no link" for `NotFoundTTL` (60 seconds). |

Keys are `link:<id>`. A cached "no link" is the value `-`.

## Tests

`cache_test.go` runs `shortener.Service` with this cache against real Redis and Postgres containers. A `countingStore` wraps the real store and counts database lookups. The tests check that:

- the second and third resolve of a link come from Redis, so Postgres sees 1 lookup;
- a missing ID below the max is cached as not found, so 3 resolves cost 1 lookup;
- an ID above the max reaches neither Redis nor Postgres;
- 50 concurrent misses for one code cost 1 Postgres lookup (`singleflight`);
- with Redis unreachable, `Resolve` still returns the URL from Postgres.

`TestReplicaFill` times simultaneous cold and expired reads on four independent services sharing a database and a Redis client.

`SetNotFound` only sets absent keys. `TestImmediateReplicaRead` covers a delayed negative write and a new link with Redis offline.

`AwaitFill(ctx, id)` claims a 50 ms lease or waits up to 35 ms for a peer (ADR 0030). `TestAbandonedFill` checks fallback if the owner disappears.
