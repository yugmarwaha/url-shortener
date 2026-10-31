# 0016: Testing approach

Status: Accepted

## Decision

- The encoder is built test-first (TDD). Tests check `decode(encode(id)) == id` and that distinct IDs give distinct codes.
- Integration tests run against real Postgres and Redis containers using `testcontainers-go`. No mocks for the database or cache.

## Alternatives

- Mocks: faster, but they hide the real database and cache behavior this project studies.

## Consequences

Tests need OrbStack running. An encoder bug is caught before any link exists, which matters because codes can never change (ADR 0003).
