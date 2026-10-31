# 0005: v1 is create, redirect, rate limiting

Status: Accepted

## Context

Strategic design means features can be added later, not that they are built now.

## Decision

v1 has `POST /shorten`, `GET /{code}`, and rate limiting. No custom aliases, expiry, analytics, deletion, or accounts.

## Consequences

Extras come after the load test passes. ADR 0004 and ADR 0007 keep room for them.
