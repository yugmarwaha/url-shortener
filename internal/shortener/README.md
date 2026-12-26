# internal/shortener

The core of the service. It validates URLs, saves them through a `Store`, turns IDs into codes with `shortcode`, and decides when to use a `Cache`. It knows nothing about HTTP or Redis.

## API

| Name | What it does |
|---|---|
| `New(store, encoder, baseURL, opts...)` | Returns a `Service`. `baseURL` starts every short link. |
| `WithCache(c)` | Option: read through `c` in `Resolve`. |
| `WithCacheObserver(f)` | Option: call `f` with the outcome of every `Resolve` lookup. |
| `(*Service).RefreshMaxID(ctx)` | Rereads the largest link ID from the store. Call it at startup and every second. |
| `(*Service).Shorten(ctx, longURL)` | Validates, saves, and returns a `Link` with `Code` and `ShortURL`. |
| `(*Service).Resolve(ctx, code)` | Returns the long URL, or `ErrNotFound`. |
| `Store` | The interface the service needs: `Create`, `Get`, and `MaxID`. `store.Store` implements it. |
| `Cache`, `CacheEntry`, `ErrCacheMiss` | The cache interface. `internal/cache` implements it with Redis. |
| `CacheHit`, `CacheNegativeHit`, `CacheMiss`, `CacheError`, `AboveMaxID` | The outcome names passed to the observer. |
| `ErrInvalidURL` | Validation failed. The wrapped message says why. |
| `ErrNotFound` | The code is malformed or no link has its ID. |

## Validation rules (ADR 0014)

`Shorten` rejects a URL if any of these is true:

- It is empty or longer than 2,048 characters.
- Its scheme is not `http` or `https`.
- It has no host.
- Its host is the host of `baseURL`, which would create a redirect loop.

`Shorten` never fetches the URL.

## How `Resolve` finds a link

1. Decode the code to an ID. A malformed code returns `ErrNotFound`.
2. If the ID is above the largest known ID, return `ErrNotFound`. Nothing is read or cached.
3. Read the cache. A hit returns the URL. A cached "not found" returns `ErrNotFound`. A Redis error is counted and skipped.
4. Read Postgres through `singleflight`, so concurrent misses for one ID share one query. Cache the answer: the URL for 24 hours, or "not found" for 60 seconds.

## Tests

`shortener_test.go` uses `memStore`, an in-memory store, because these tests check validation, not the database (ADR 0021). The cache behavior is tested against real Redis and Postgres in `internal/cache`.

`WithReplicas()` publishes creates and rechecks the maximum on higher IDs before step 2 (ADR 0028).

`FillCoordinator.AwaitFill` lets a local singleflight leader wait briefly for a peer on a cache miss with `WithReplicas`. Cache errors bypass coordination.

`hot.go` adds `WithHotCache()`. Before step 3 the service checks a bounded table of positive results. `LocalHit` counts these reads. `TestHotLinks` covers collisions and expiry. `BenchmarkResolve` compares a hot lookup with the uncached in-memory test store.
