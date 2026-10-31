# 0021: Use an in-memory store only in service unit tests

Status: Accepted

## Context

ADR 0016 rules out mocks for the database. The validation rules in `internal/shortener` have many cases, and each case does not need Postgres.

## Decision

`internal/shortener/shortener_test.go` uses `memStore`, a slice-backed store. It covers validation and the shorten-then-resolve flow. Real Postgres still backs the tests in `internal/store` and the end-to-end test in `internal/httpapi`.

## Consequences

Validation tests run in milliseconds. Database behavior is still tested only against real Postgres, so ADR 0016 holds where it matters.
