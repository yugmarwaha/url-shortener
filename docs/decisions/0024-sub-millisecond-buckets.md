# 0024: Add sub-millisecond histogram buckets

Status: Accepted. Replaces the bucket list in ADR 0022.

## Context

In the baseline load test, Postgres select p99 came out as exactly 0.5 ms at every step from 2,000 req/s up. That is the lowest bucket bound from ADR 0022. Every query faster than 0.5 ms landed in the same bucket, so the real p99 could be anywhere below it.

## Decision

Add buckets at 0.1 ms and 0.25 ms. The list is now 0.1 ms, 0.25 ms, 0.5 ms, 1 ms, 2.5 ms, 5 ms, 10 ms, 25 ms, 50 ms, 100 ms, 250 ms, 500 ms, 1 s, and 2.5 s.

## Consequences

Each histogram series gets two more buckets, which is a small cost. Redis and Postgres lookups below 0.5 ms are now measured within 0.15 ms or better. That precision matters for comparing the cache against Postgres in milestone 6.
