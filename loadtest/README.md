# loadtest

k6 scripts that measure the service against the SLO in ADR 0002. ADR 0023 explains the test design.

| Path | Contents |
|---|---|
| `baseline.js` | Stepped test: 500, 1,000, 2,000, 3,000, 4,000, then 5,000 req/s by default |
| `abuse.js` | One attacker IP sends 2,000 redirects/s and 50 creates/s for 60 seconds |
| `data/codes.txt` | Codes written by `cmd/seed`. Git ignores this folder because the codes depend on your local key. |

## How `baseline.js` sends traffic

- It starts requests at a fixed rate, whether or not earlier ones have finished. A slow server gets more pending requests, not fewer.
- 99% of requests are redirects and 1% are creates.
- Redirects pick codes from `data/codes.txt` with a power-law pattern. Code number `i` gets clicks in proportion to `1/(i+1)`.
- Each step ramps for 10 seconds, then holds for 60 seconds. Every request is tagged `step:<rate>`, or `step:ramp` during a ramp.
- It does not follow redirects. It measures the 302 response itself.

## Run the baseline

1. Start the stack with `docker compose up -d --build --wait`.
2. Seed 100,000 links (see `cmd/seed/README.md`).
3. From the repo root, run:

	```bash
	k6 run loadtest/baseline.js
	```

4. Read the per-step results at the top of the output. Each step has a line for redirect p99 and a line for error rate. A tick means the step met the SLO.
5. Write the results to the Notion results page right away. The `record-results` rule lists the fields.

The full run takes about 7 minutes.

## Run the SLO test

The SLO in ADR 0002 asks for 5,000 req/s held for 5 minutes. With k6's address on the allowlist, run:

```bash
STEPS=5000 HOLD_S=300 k6 run loadtest/baseline.js
```

To test the fallback with Redis down, run `docker compose stop redis` first and `docker compose start redis` after. Use `HOLD_S=120` to keep the run short.

## Run the abuse test

`abuse.js` needs the rate limiter to see k6 as a normal client, so the allowlist must be empty.

1. Restart the app with an empty allowlist:

	```bash
	RATE_LIMIT_ALLOWLIST= docker compose up -d --wait app
	```

2. Run `k6 run loadtest/abuse.js`.
3. Check that `redirect_limited` is above 90% and `create_limited` is above 99%. On the dashboard, Postgres inserts per second should stay near zero.

For `baseline.js`, the k6 address must be on the allowlist, or the limiter blocks the test. With OrbStack, requests from the Mac reach the container from the Docker network gateway. Find that address on the dashboard's rate limiter panel, or in the app's logs, and put it in `RATE_LIMIT_ALLOWLIST` in `.env`.

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `BASE_URL` | `http://localhost:8080` | Service address |
| `STEPS` | `500,1000,2000,3000,4000,5000` | Total requests per second at each step |
| `RAMP_S` | `10` | Seconds to ramp between steps |
| `HOLD_S` | `60` | Seconds to hold each step |
| `CODES` | `./data/codes.txt` | Code file, relative to this folder |

For a 15-second check that the script works, run `STEPS=100,200 RAMP_S=2 HOLD_S=5 k6 run loadtest/baseline.js`.

## Limits of these numbers

k6 runs on the same Mac as the service and competes with it for CPU. Requests also pass through OrbStack's port forwarding. The numbers are good for before-and-after comparison on this machine, not as production figures (ADR 0006).
