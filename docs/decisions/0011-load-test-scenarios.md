# 0011: Separate capacity and abuse tests

Status: Accepted

## Context

k6 sends all traffic from one IP, which a per-IP limiter would block.

## Decision

1. Capacity test: limiter on, k6's IP allowlisted. Measures ADR 0002's target.
2. Abuse test: k6 acts as one attacker. Expect mostly `429` responses and flat Postgres load.

## Consequences

Each test answers one question. The allowlist exists only through config.
