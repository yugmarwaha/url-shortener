# 0023: Load test design

Status: Accepted

## Context

A load test only means something if its traffic looks like the traffic the SLO describes (ADR 0002), and if it can show where the service breaks, not only whether it passed.

## Decision

- Use k6's `ramping-arrival-rate` executor. k6 starts requests at a fixed rate, whether or not earlier ones have finished (an open model).
- Step the total rate through 500, 1,000, 2,000, 3,000, 4,000, and 5,000 req/s. Ramp for 10 seconds and hold each step for 60 seconds.
- Send 99% redirects and 1% creates.
- Seed 100,000 links with `cmd/seed`. Redirects pick codes with a power-law (Zipf) pattern, where code `i` has weight `1/(i+1)`.
- Tag every request with its step, and set one threshold per step, so k6 reports each step separately.
- Do not follow redirects.

## Alternatives

- A fixed number of virtual users (a closed model). Each user waits for a response before sending the next request, so a slow server receives less load and reports better latency than real users see. This is called coordinated omission.
- A single run at 5,000 req/s. It shows pass or fail, not the rate where the service starts to fail.
- Uniform random codes. Every link equally popular does not match real traffic, and it would make the cache look worse than it is in milestone 6.

## Consequences

The highest step that meets the SLO is the service's capacity on this machine. The same script, seed size, and pattern run again after each change, so the results compare fairly.
