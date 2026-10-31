# 0007: Derive codes from IDs; migrations only

Status: Accepted

## Context

ADR 0003 makes the code reversible, so `decode(code)` gives the row ID.

## Decision

- Table: `links(id BIGINT PRIMARY KEY, long_url TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL)`.
- No `code` column. Redirects look up rows by primary key.
- No deduplication: each submission gets a new code.
- Schema changes only through numbered migration files (`golang-migrate`).

## Alternatives

- Store `code` with a unique index: an extra index to maintain on every insert.
- Deduplicate long URLs: a unique index on `long_url` slows inserts and makes per-link features share one row.

## Consequences

The table and its one index stay small. The schema history lives in git.
