# 0013: JSON API shape

Status: Accepted

## Decision

- `POST /shorten` with body `{"url": "..."}` returns `201 {"code": "...", "short_url": "..."}`.
- `GET /{code}` returns `302` with a `Location` header.
- Errors return `{"error": "..."}` with `400` (invalid input), `404` (unknown code), or `429` (rate limited).

## Consequences

Clients handle one error format. Status codes carry the meaning; the message is for humans.
