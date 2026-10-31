# 0019: Encoder parameters

Status: Accepted

## Context

ADR 0003 chose a keyed Feistel scramble plus base62. Every parameter below shapes the public code format, so none can change after the first link is shared.

## Decision

- Alphabet order: `0-9`, then `A-Z`, then `a-z`.
- Codes are exactly 7 characters, left-padded with `0`. Valid IDs are 0 to 62^7 - 1.
- Feistel network on 42 bits (two 21-bit halves), the smallest power of two above 62^7.
- 6 rounds.
- Cycle walking: if a scrambled value is 62^7 or more, scramble it again until it fits.
- Round function: XOR the half with a round key, then apply the splitmix64 finalizer.
- Round keys: the first 8 bytes of SHA-256(round number || key). The key must be at least 16 bytes.

## Alternatives

- HMAC-SHA256 as the round function: cryptographically stronger, but slower. The goal is codes that can't be guessed by counting, not encryption.
- 4 rounds: the theoretical minimum for a strong scramble with an ideal round function. 6 adds margin because splitmix64 is not ideal.

## Consequences

Encode takes about 28 ns and decode about 13 ns on an M4 (see the results page in Notion). `TestGoldenCodes` pins exact outputs, so any accidental change to these parameters fails the tests.
