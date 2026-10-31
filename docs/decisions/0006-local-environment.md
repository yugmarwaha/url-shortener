# 0006: Docker Compose on OrbStack, k6 on the host

Status: Accepted

## Context

The project must run and be load tested on an M4 Mac (10 cores, 24 GB RAM).

## Decision

- Docker Compose runs the app, Postgres, Redis, Prometheus and Grafana, on OrbStack.
- k6 runs natively on macOS as the load generator.

## Consequences

The load generator shares the CPU with the service, so results are good for before/after comparison, not as production numbers. Every reported result states the hardware and this setup.
