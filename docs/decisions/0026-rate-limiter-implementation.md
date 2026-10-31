# 0026: Rate limiter implementation details

Status: Accepted

## Context

ADR 0010 chose a token bucket per IP in Redis, updated by a Lua script. ADR 0015 set the numbers. Building it raised three more questions: whose clock the bucket uses, which IP counts as the client, and how the limiter attaches to routes.

## Decision

- The Lua script reads Redis's clock with `TIME`, not the app's.
- The client IP is the TCP peer address. `X-Forwarded-For` is ignored.
- `httpapi.Routes` takes a `Limit` function and wraps each route with it by name (`shorten`, `redirect`). `cmd/server` passes `Limiter.Wrap`.
- A blocked request gets `429`, a `Retry-After` header in whole seconds, and the usual JSON error body.
- Bucket keys expire after `ceil(Burst / Rate) + 1` seconds of no use.

## Alternatives

- Use the app's clock. Two app instances with clocks a few hundred milliseconds apart would refill the same bucket at different rates.
- Trust `X-Forwarded-For`. An attacker would send a different fake IP with every request and never be limited. Behind a real load balancer, the app should read the header that the load balancer sets, and only that one.
- Make keys never expire. Every IP ever seen would stay in Redis memory.

## Consequences

All instances agree on every bucket. A client cannot dodge the limit by setting a header. Without a proxy in front, every client behind one NAT shares a bucket. That is acceptable at these limits. Redis holds one small hash per active IP and route.
