# internal/store

Reads and writes the `links` table in Postgres. This is the only package that contains SQL for links.

## API

| Name | What it does |
|---|---|
| `New(pool)` | Returns a `Store` that uses the pool. |
| `(*Store).Create(ctx, longURL)` | Inserts a row and returns its new ID from the identity column. |
| `(*Store).Get(ctx, id)` | Returns the long URL for `id`, or `ErrNotFound`. |

The same URL saved twice gets two IDs. There is no deduplication (ADR 0007).

## Tests

`store_test.go` runs against a real Postgres container from `internal/testdb`. It checks create-then-get, a missing ID, and the database's 2,048-character limit.
