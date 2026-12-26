# internal/ratelimit

Limits requests per client IP with a token bucket in Redis (ADR 0010, ADR 0015, ADR 0026).

## API

| Name | What it does |
|---|---|
| `Rule{Rate, Burst}` | One bucket: `Rate` tokens per second, holding at most `Burst`. |
| `New(rdb, rules, allowlist, observe)` | Returns a `Limiter`. `rules` maps a route name to its `Rule`. `observe` gets the route and an outcome for every request. |
| `(*Limiter).Wrap(route, next)` | Limits `next` with the rule for `route`. Unknown routes are not limited. |
| `(*Limiter).Allow(ctx, key, rule)` | Spends one token from the bucket at `key`. Returns whether the request may go ahead and how long until a token is free. |
| `ParseAllowlist(s)` | Parses `"127.0.0.1,192.168.0.0/16"` into prefixes. |
| `Allowed`, `Limited`, `Allowlisted`, `Error` | Outcome names passed to `observe`. |

## How a request is checked

1. Take the client IP from the TCP peer address. `X-Forwarded-For` is ignored, because any client can set it.
2. If the IP is on the allowlist, let the request through.
3. Run `bucketScript` in Redis on the key `rl:<route>:<ip>`. The Lua script refills the bucket from Redis's own clock, then spends a token if one is there. It runs as one atomic step.
4. If a token was spent, let the request through. If not, answer `429` with a `Retry-After` header in whole seconds and `{"error": "rate limit exceeded"}`.
5. If Redis fails, let the request through (fail open, ADR 0009).

Each bucket key expires after `ceil(Burst / Rate) + 1` seconds of no use. By then the bucket would have refilled anyway, so the key is no longer needed.

## Tests

`ratelimit_test.go` runs against a real Redis container. It checks the burst, refill timing, separate buckets per IP, the allowlist, fail-open with Redis down, and that 100 concurrent requests against a bucket of 10 let exactly 10 through.

The server calls `WithLocalFallback()` before registering handlers. On Redis errors, `FallbackAllowed` and `FallbackLimited` report the local decision. `TestLocalFallbackBoundsBurst` checks the burst and retry header. See ADR 0027.

`TestConcurrentFallback` checks 100 concurrent requests, separate route quotas and the allowlist with Redis offline.
