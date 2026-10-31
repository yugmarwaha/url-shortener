# 0017: Postgres connection pool of 20

Status: Accepted

## Context

Little's Law: connections busy = queries per second × seconds per query. Postgres sees about 200 queries/s (50 inserts plus cache misses) at about 2 ms each: 200 × 0.002 = 0.4 busy on average.

## Decision

Use a `pgx` pool with a maximum of 20 connections.

## Consequences

Large margin for spikes and for Redis outages (ADR 0009), when every redirect hits Postgres. The pool-in-use metric (ADR 0012) checks the estimate during load tests.
