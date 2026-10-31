# internal/testdb

Test helper. `New(t)` starts a Postgres 17 container, applies `migrations.Up`, and returns a connection pool. `NewRedis(t)` starts a Redis 7.4 container and returns a client. Each container is removed when the test ends.

Each call starts a fresh, empty container, so tests never share data. Each start takes a few seconds. OrbStack must be running.

Only test files import this package.
