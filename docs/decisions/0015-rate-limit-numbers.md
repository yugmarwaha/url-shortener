# 0015: Rate limit numbers

Status: Accepted

## Context

ADR 0010 chose a token bucket per IP. This sets the rate (refill) and burst (bucket size).

## Decision

| Endpoint | Rate | Burst |
|---|---|---|
| `POST /shorten` | 10 per minute | 20 |
| `GET /{code}` | 100 per second | 200 |

## Consequences

A person pasting many links at once is fine; a script creating links nonstop gets `429`. Creates are limited much harder because they grow the database.
