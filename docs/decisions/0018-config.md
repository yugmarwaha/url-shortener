# 0018: Config from environment variables

Status: Accepted

## Decision

- All config comes from environment variables.
- The Feistel key has no default. The app exits at startup if it is missing.

## Alternatives

- A default key: easy to ship by accident, and changing it later breaks every link (ADR 0003).

## Consequences

Local runs need a `.env` file. The key is never in the code.
