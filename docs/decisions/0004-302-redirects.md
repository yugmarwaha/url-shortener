# 0004: Redirect with 302

Status: Accepted

## Context

Browsers may cache a 301 indefinitely, so later clicks never reach the server. That cannot be undone for links already shared.

## Decision

Redirect with `302 Found`.

## Consequences

Every click reaches the service, which keeps analytics and link editing possible later. The cost is more traffic, which the Redis cache absorbs.
