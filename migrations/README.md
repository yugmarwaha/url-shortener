# migrations

Numbered SQL files that define the database schema (ADR 0007). They are compiled into the binary, and the app applies them on start (ADR 0020).

| File | Change |
|---|---|
| `0001_create_links.up.sql` | Creates `links`: `id` (identity, primary key), `long_url` (at most 2,048 characters), `created_at` |
| `0001_create_links.down.sql` | Drops `links` |
| `migrations.go` | `Up(databaseURL)` applies every migration not yet applied |

golang-migrate records the applied version in the `schema_migrations` table.

## Add a migration

1. Create `NNNN_name.up.sql` and `NNNN_name.down.sql` with the next number.
2. Add a row to the table above.
3. Never edit a migration that has already been applied anywhere. Add a new one instead.
