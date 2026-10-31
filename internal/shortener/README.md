# internal/shortener

The core of the service. It validates URLs, saves them through a `Store`, and turns IDs into codes with `shortcode`. It knows nothing about HTTP.

## API

| Name | What it does |
|---|---|
| `New(store, encoder, baseURL)` | Returns a `Service`. `baseURL` starts every short link. |
| `(*Service).Shorten(ctx, longURL)` | Validates, saves, and returns a `Link` with `Code` and `ShortURL`. |
| `(*Service).Resolve(ctx, code)` | Returns the long URL, or `ErrNotFound`. |
| `Store` | The interface the service needs: `Create` and `Get`. `store.Store` implements it. |
| `ErrInvalidURL` | Validation failed. The wrapped message says why. |
| `ErrNotFound` | The code is malformed or no link has its ID. |

## Validation rules (ADR 0014)

`Shorten` rejects a URL if any of these is true:

- It is empty or longer than 2,048 characters.
- Its scheme is not `http` or `https`.
- It has no host.
- Its host is the host of `baseURL`, which would create a redirect loop.

`Shorten` never fetches the URL.

## Tests

`shortener_test.go` uses `memStore`, an in-memory store, because these tests check validation, not the database (ADR 0021).

The Redis cache will be added inside `Resolve` in milestone 6, so callers do not change.
