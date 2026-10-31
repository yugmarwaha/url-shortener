# 0014: URL validation

Status: Accepted

## Context

Stored URLs are served to every clicker, so bad input becomes everyone's problem.

## Decision

- Accept only `http` and `https`.
- Require a host. Maximum length 2,048 characters.
- Reject URLs that point to the shortener's own host, which would create redirect loops.
- Do not fetch the URL to check it.

## Alternatives

- Fetch the URL to confirm it loads: slow, and it enables SSRF (making the server request internal addresses).

## Consequences

Validation is fast and local. Dead links can still be shortened.
