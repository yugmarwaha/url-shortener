# 0012: Prometheus metrics and a Grafana dashboard

Status: Accepted

## Context

k6 reports the outcome (p99, errors). It does not explain the cause.

## Decision

Expose `/metrics` for Prometheus: request latency, cache hit ratio, Postgres query time, pool connections in use, rate-limit rejections, Redis fallback count. Run Prometheus and Grafana in Compose with one dashboard.

## Consequences

Each load test can be explained, for example "p99 rose when the cache hit ratio dropped". Two more containers, about 1 GB of images.
