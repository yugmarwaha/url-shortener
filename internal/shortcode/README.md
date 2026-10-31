# internal/shortcode

Turns a database ID into a 7-character code and back (ADR 0003, ADR 0019).

## API

| Name | What it does |
|---|---|
| `New(key)` | Returns an `Encoder`. Fails if `key` is shorter than 16 bytes. |
| `(*Encoder).Encode(id)` | Returns the code for `id`. Fails if `id` is `MaxID` or more. |
| `(*Encoder).Decode(code)` | Returns the ID for `code`, or `ErrInvalidCode` if the code has the wrong length or a character outside base62. |
| `Length` | 7 |
| `MaxID` | 62^7, about 3.5 trillion |

## How a code is made

1. A 6-round Feistel network scrambles the ID as a 42-bit number.
2. If the result is `MaxID` or more, the network runs again until the result fits (cycle walking).
3. The result is written in base62 with the alphabet `0-9A-Za-z`, padded to 7 characters.

Decode runs the same steps backward.

## Tests

`shortcode_test.go` checks round trips, no collisions in the first million IDs, code length, unrelated codes for neighboring IDs, and key separation. `TestGoldenCodes` pins exact outputs. If it fails, the code format changed, and every shared link would break.

Every constant in `shortcode.go` is part of the public URL format. Changing one breaks existing links.
