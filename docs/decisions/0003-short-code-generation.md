# 0003: Sequence + Feistel scramble + base62 codes

Status: Accepted

## Context

A short code is a public contract. Once shared, it must resolve forever, so the scheme cannot change later.

## Decision

1. Get the next ID from a Postgres sequence.
2. Scramble it with a keyed Feistel network: a bijection over 0 to 62^7 - 1.
3. Encode the result as a fixed 7-character base62 string.

`encode(id) -> code` and `decode(code) -> id` live in one module. Nothing else knows the scheme. The Feistel key comes from config.

## Alternatives

- Hash the URL: collisions need checks and retries.
- Random codes: collision checks slow down as the table fills.
- Plain counter + base62: no collisions, but codes are sequential and anyone can enumerate every link.
- Snowflake IDs: built for many generators; codes come out long.

## Consequences

No collisions, no retries, codes look random. 62^7 is about 3.5 trillion codes. Losing or changing the key breaks every link, so the key is permanent.
