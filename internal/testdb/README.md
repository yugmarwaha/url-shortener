# internal/testdb

Test helper. `New(t)` starts a Postgres 17 container, applies `migrations.Up`, and returns a connection pool. The container is removed when the test ends.

Each call starts a fresh, empty database, so tests never share rows. Each start takes a few seconds. OrbStack must be running.

Only test files import this package.
