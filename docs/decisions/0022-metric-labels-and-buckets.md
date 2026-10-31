# 0022: Metric labels, buckets, and registry

Status: Accepted

## Context

ADR 0012 chose Prometheus metrics. Three details decide whether those metrics stay useful under load: what goes in labels, where the histogram buckets sit, and how the app measures Postgres.

## Decision

- Label requests by the mux pattern (`GET /{code}`), never by the raw path. Requests that match no route get `route="unmatched"`.
- Label queries by the first SQL word (`select`, `insert`).
- Use histogram buckets from 0.5 ms to 2.5 s, dense around 50 ms because the SLO is p99 under 50 ms.
- Time queries with a pgx `QueryTracer`, so `internal/store` contains no metrics code.
- Read pool counts from `pgxpool.Stat()` on each scrape.
- Give each `Metrics` its own registry instead of Prometheus's global one.

## Alternatives

- Label by raw path. Each short code would become its own series. A million links would mean a million series, and Prometheus would run out of memory.
- Default buckets (5 ms to 10 s). They have no bound between 25 ms and 100 ms, so p99 near the 50 ms SLO would be a rough guess.
- Time queries inside `store`. That mixes measurement into storage code and misses any query added later.

## Consequences

The number of series stays fixed no matter how many links exist. p99 near 50 ms is measured within one bucket's width. Tests create their own `Metrics` and never see counts from other tests.
