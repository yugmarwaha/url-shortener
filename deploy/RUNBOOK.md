# Restore redirects

1. Open the dashboard and Prometheus `/alerts`. Check the affected instances. Compare a known synthetic redirect's status and Location with its expected value. Never follow the redirect during the probe.
2. For **ShortenerUnavailable**, check the scrape target and app process. Check `/health` on each instance. Redis alone can return 503 while redirects work. Keep healthy redirect paths in service.
3. For **RedisFallback**, check Redis connectivity, memory and eviction. Compare local decisions with the normal 429 rate. Each process enforces a separate quota. Restore Redis without flushing keys. Confirm health returns 200 and fallback rates decay. Hot local hits can hide an outage until a cache miss.
4. For **PoolPressure**, check SELECT traffic, pool waits and database latency. Stop synthetic load. Check the database connection budget before adding replicas. Each can open 20 connections.
5. For **SlowRedirects** or **RedirectErrors**, compare client and server p99, database latency and Redis errors. If only client time rose, check generator CPU, drops and network latency. If errors began with a change, roll back to the last working binary with the same key and database.
6. Verify the synthetic destination again. Confirm p99 below 50 ms, 5xx below 0.1% and alerts cleared over two full query windows. Check 429s and incorrect destinations separately.

Alerts evaluate locally. This stack has no notification receiver. Compose scrapes one app. Add each replica as a separate target under the same job in a multi-process deployment.
