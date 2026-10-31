# cmd/seed

Inserts test links straight into Postgres for load tests, then writes each link's code to a file, one per line.

It needs `DATABASE_URL` and `SHORTCODE_KEY`. The key must match the app's key, or the codes will not resolve.

| Flag | Default | Meaning |
|---|---|---|
| `-n` | `100000` | Number of links to insert |
| `-out` | `loadtest/data/codes.txt` | File for the codes |

The links point to `https://example.com/seed/1` and up. One `INSERT ... SELECT generate_series` statement adds them all, so 100,000 links take about a second.

To run it against the Compose database from the repo root:

```bash
set -a; . ./.env; set +a
DATABASE_URL=postgres://shortener:shortener@localhost:5433/shortener?sslmode=disable go run ./cmd/seed
```

Each run adds new links. It never deletes old ones.
