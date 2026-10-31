# 0020: Apply migrations when the app starts

Status: Accepted

## Context

ADR 0007 requires every schema change to go through a numbered migration file. Something has to apply those files to each database: the Compose database, and the throwaway databases in integration tests.

## Decision

The SQL files in `migrations/` are compiled into the binary with Go's `embed`. On startup, `cmd/server` calls `migrations.Up` before it opens the connection pool. Tests call the same function through `internal/testdb`.

golang-migrate takes a Postgres advisory lock while it runs. If several app instances start at once, one applies the migrations and the others wait.

## Alternatives

- A separate `migrate` container in Compose. That is closer to how large teams deploy. It also adds a second path that tests would not use, so the two paths could drift.
- Apply migrations by hand with the `migrate` CLI. Someone eventually forgets.

## Consequences

The app, the tests, and every developer machine apply the same files in the same way. A migration that fails stops the app from starting, so a broken schema never serves traffic.
