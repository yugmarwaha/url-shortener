# Glossary

Every term used in this project's design, in plain words. Grouped by topic.

## Measuring performance

- **req/s (requests per second)**: how many requests the service handles each second. Also called throughput.
- **Latency**: how long one request takes, from sending it to getting the answer.
- **p99 latency**: sort all request times from fastest to slowest; p99 is the time 99% of requests finish under. "p99 = 50 ms" means only 1 in 100 requests is slower than 50 ms. We use p99, not the average, because the average hides the slow requests users actually notice.
- **SLO (service level objective)**: the target we promise, for example "p99 under 50 ms, errors under 0.1%". It turns "is it fast enough?" into pass or fail.
- **Read:write ratio**: how many reads (redirects) happen per write (new short link). We assume 100:1.
- **Load test**: sending a lot of fake traffic on purpose to see where the service slows down or breaks.
- **k6**: the tool that sends that fake traffic and reports latency and errors.
- **Open model (arrival rate)**: the load test starts N requests every second whether or not earlier ones finished, like real users who don't wait for each other.
- **Closed model (virtual users)**: a fixed number of fake users who each wait for a response before sending again. If the server slows, they send less.
- **Coordinated omission**: the error a closed model makes. The test eases off exactly when the server struggles, so latency looks better than real users would see it.
- **VU (virtual user)**: one k6 worker that sends requests. In an open model, k6 adds VUs when responses are slow so it can keep the rate.
- **Dropped iterations**: requests k6 wanted to send but couldn't, because all its VUs were busy waiting. A sign the server can't keep up.
- **Saturation**: the point where a resource (CPU, connections, disk) is fully used and extra load turns into waiting.
- **Bottleneck shift**: fixing the slowest part moves the limit to the next slowest part. Without the cache the limit was the 20-connection pool; with it, the limit became the laptop running both k6 and the service.
- **Client-side vs server-side latency**: k6 measures the whole trip (client-side). The app measures only the time inside its handler (server-side). A big gap means requests wait before reaching the app, for example in the network or a busy CPU.
- **Zipf (power-law) pattern**: link number i gets clicks in proportion to 1/i. Link 1 gets twice the clicks of link 2 and ten times those of link 10.
- **Seeding**: filling the database with test data before a test.
- **Port forwarding**: OrbStack passing traffic from a port on your Mac into a container. It adds a little latency and CPU.
- **Bottleneck**: the slowest part of the system, the one that limits everything else.
- **Little's Law**: requests in progress = requests per second × seconds per request. 200 queries/s × 0.002 s each = 0.4 queries running at any moment. We use it to size the connection pool.

## Short codes

- **Short code**: the part after the slash, like `k8Fq2Lm` in `http://localhost:8080/k8Fq2Lm`.
- **Base62**: writing a number using 62 symbols (0-9, A-Z, a-z) instead of 10 digits. Bigger numbers fit in fewer characters. 7 base62 characters can hold about 3.5 trillion values.
- **Sequence**: a Postgres counter that hands out 1, 2, 3… and never gives the same number twice.
- **Collision**: two different long URLs ending up with the same short code. Our design makes this impossible.
- **Enumeration**: guessing every link by counting up (`/1`, `/2`, `/3`…). Plain counters allow it; scrambling prevents it.
- **Bijection**: a perfect one-to-one shuffle. Every input maps to exactly one output and back, so nothing collides and you can always reverse it.
- **Feistel network**: a well-known recipe for building that kind of reversible shuffle from a secret key. ID 1 becomes some random-looking number, ID 2 another, never the same.
- **Encode / decode**: `encode(id)` turns a database ID into a short code; `decode(code)` turns it back.
- **Round**: one mixing step of the Feistel network. We run 6. Each round swaps the two halves and mixes one with the key; more rounds make the output look more random.
- **Round key**: a different secret number for each round, made from the main key.
- **Cycle walking**: the scramble works on numbers up to 2^42, which is more than fit in 7 characters (62^7). If the result is too big, scramble it again until it fits. It still never collides.
- **XOR**: a bit operation that flips bits where the key has a 1. Doing it twice with the same key undoes it, which is why Feistel rounds can be reversed.
- **Golden test**: a test that checks exact known outputs (ID 1 → `TJtnPXf`). If anyone changes the format by accident, it fails before existing links break.
- **Benchmark**: a test that measures how long a function takes, here in nanoseconds (ns, a billionth of a second).
- **Allocation**: asking for new memory. Fewer allocations means less work for Go's garbage collector, which cleans up unused memory.

## HTTP

- **Redirect**: the server answers "go to this other URL instead" and the browser follows it.
- **301 (Moved Permanently)**: "this moved forever". Browsers may remember it and stop asking our server.
- **302 (Found)**: "go there for now". The browser asks our server every time.
- **400 / 404 / 429**: bad request / not found / too many requests (rate limited).
- **5xx**: server errors. These count against the SLO.
- **SSRF (server-side request forgery)**: tricking a server into making requests to places it shouldn't, like internal machines. A reason we don't fetch submitted URLs.

## Database

- **Postgres**: the database where links are stored permanently.
- **Primary key**: the unique ID of each row. Looking a row up by it is the fastest possible query.
- **Index**: a lookup structure that makes searching a column fast, but slows every insert a little.
- **Deduplication**: giving the same long URL the same short code every time. We don't do it.
- **Migration**: a numbered SQL file that changes the database structure, kept in git. Every machine applies the same files in the same order.
- **Connection pool**: a set of open database connections the app reuses, because opening a new one per request is slow.
- **Identity column**: a column Postgres fills with the next number from its own sequence. `links.id` is one, so the app never picks IDs.
- **CHECK constraint**: a rule the database enforces on every row. `links` rejects any `long_url` over 2,048 characters, even if app code has a bug.
- **Advisory lock**: a lock the app asks Postgres for by name. golang-migrate uses one so two app instances never run the same migration at once.
- **Embedded files**: files compiled into the Go binary with `//go:embed`. The migrations ship inside the app, so the app can't run with the wrong SQL files.

## Caching

- **Cache**: a fast copy of data kept in memory so we don't ask the slower database every time.
- **Redis**: the in-memory store we use as the cache (and for rate limiting).
- **Cache hit / miss**: the answer was in the cache / it wasn't, so we had to ask Postgres.
- **Cache hit ratio**: the share of requests answered by the cache. 97% means only 3 in 100 reach Postgres.
- **Cache-aside**: the app checks the cache first; on a miss it reads the database and saves the answer in the cache for next time.
- **Write-through**: saving to the cache at the same moment as the database, on every write. We don't do this.
- **TTL (time to live)**: how long a cache entry lasts before Redis deletes it.
- **Eviction / LRU**: when the cache is full it must delete something. LRU (least recently used) deletes whatever hasn't been read for the longest time.
- **Power law**: a few links get most of the clicks, most links get almost none. It's why a small cache covers most traffic.
- **Stale data**: a cached copy that no longer matches the database. Can't happen in v1 because links never change.
- **Cache penetration**: requests for codes that don't exist always miss the cache and always hit the database.
- **Negative caching**: also caching "this doesn't exist", so repeated requests for fake codes stop at the cache.
- **Cache stampede (thundering herd)**: a popular entry expires and hundreds of requests hit the database at the same moment for the same row.
- **singleflight**: a Go tool that lets only one of those identical requests query the database while the rest wait and share its answer.
- **Cache warm-up**: the first minutes after a cache starts empty, when most lookups miss. Our hit ratio was 91.5% in the first step and 99.6% a minute later.
- **Max-ID check**: the service remembers the largest link ID. A code that decodes to a bigger ID can't exist, so it gets a 404 without touching Redis or Postgres.
- **Fail fast**: give up on a broken dependency in milliseconds instead of waiting seconds. Our Redis client times out after 100 ms and never retries, so a dead cache barely slows requests.
- **Interface (Go)**: a list of methods a type must have. `shortener` asks for any `Cache`; `internal/cache` provides one backed by Redis. Swapping Redis for something else wouldn't touch `shortener`.

## Rate limiting

- **Rate limiting**: capping how many requests one client can make, to stop abuse.
- **Token bucket**: each client has a bucket of tokens. Each request spends one token. Tokens refill at a steady rate. Empty bucket = request rejected with 429.
- **Rate (refill rate)**: how fast tokens come back, for example 10 per minute. This is the long-run average a client can sustain.
- **Burst (bucket size)**: the most tokens the bucket can hold. It's how many requests a client can send at once after being idle, before the refill rate takes over.
- **Fixed window / sliding window**: other rate-limit methods that count requests per time window instead of using tokens.
- **Atomic**: an operation that happens all at once, so two requests can't both read "1 token left" and both spend it.
- **Lua script**: a small program Redis runs as one atomic step. We use it for check-and-spend.
- **Allowlist**: IPs that skip the rate limiter. Used so our own load test isn't blocked.
- **Fail open / fail closed**: when the rate limiter is broken, let everyone through (open) or block everyone (closed).
- **Retry-After**: a response header on a 429 that tells the client how many seconds to wait. Creates refill one token every 6 seconds, so the header says 6.
- **Redis `TIME`**: Redis's own clock. The rate-limit script uses it so every app instance agrees on time.
- **X-Forwarded-For**: a header that proxies use to pass along the original client IP. Any client can also fake it, so the limiter ignores it.
- **NAT**: many devices sharing one public IP, like everyone on one office Wi-Fi. They share one rate-limit bucket.
- **Docker gateway**: the address that traffic from your Mac appears to come from inside a container. Here it is `192.168.97.1`, which is why that address is on the allowlist for load tests.

## Infrastructure and tooling

- **Container**: a packaged program with everything it needs, running isolated from the rest of the Mac.
- **Docker Compose**: one file that starts all the containers (app, Postgres, Redis…) together.
- **OrbStack**: the app that runs Docker containers on your Mac.
- **Prometheus**: collects numbers (metrics) from the app every few seconds.
- **Grafana**: draws graphs of those numbers.
- **Metrics**: numbers the app reports about itself, like cache hit ratio or request latency.
- **Scrape**: Prometheus fetching `/metrics` from the app. Ours scrapes every 5 seconds.
- **Counter**: a metric that only goes up, like total requests. Graphs show its rate: how fast it grows per second.
- **Gauge**: a metric that goes up and down, like connections in use right now.
- **Histogram**: a metric that sorts each measurement into buckets, such as "under 1 ms" or "under 5 ms". Prometheus estimates p50, p95, and p99 from the bucket counts.
- **Bucket**: one range in a histogram. Percentiles can only be as precise as the buckets around them, so ours are dense near the 50 ms SLO.
- **Label**: a name-value pair on a metric, like `route="GET /{code}"`. Each distinct set of labels is a separate series.
- **Series**: one line on a graph: a metric plus one set of label values.
- **Cardinality**: how many series a metric has. Putting every short code in a label would create one series per link and use up Prometheus's memory.
- **Middleware**: code that wraps every HTTP handler. Ours records the route, status, and time of each request.
- **Tracer**: a hook pgx calls at the start and end of every query. Ours times each one.
- **Dashboard provisioning**: Grafana loading data sources and dashboards from files at startup, so nobody sets them up by hand.
- **Environment variable**: a setting passed to the app from outside the code, like the Feistel key.
- **`.env` file**: a local file holding environment variables. Git ignores it so secrets never get committed; `.env.example` shows which variables exist.
- **Dockerfile**: the recipe for building the app's container image.
- **Multi-stage build**: a Dockerfile that compiles in one container (with Go installed) and copies only the finished program into a small second one. The final image is tiny and has no build tools.
- **Volume**: storage that outlives a container. Postgres data lives in one, so stopping containers doesn't delete your links.
- **Health check**: an endpoint (`/health`) that reports whether the app and its dependencies are working. Compose and load balancers use it to decide if the app is ready.
- **Graceful shutdown**: when told to stop, the server stops taking new requests but finishes the ones in progress, so nobody gets a broken response during a restart.

## Design and process

- **Tactical vs strategic programming**: doing whatever is fastest now vs spending a little more time for a better design (John Ousterhout).
- **Deep module**: a part of the code with a small, simple interface that hides a lot of work, like `encode(id)`.
- **ADR (architecture decision record)**: a short file recording one design decision and why. Ours live in `docs/decisions/`.
- **Unit test**: tests one small piece of code alone.
- **Integration test**: tests pieces working together, here against a real Postgres and Redis.
- **Mock**: a fake stand-in for a real dependency. We avoid them for the database and cache.
- **Fake**: a small working stand-in, like `memStore`, which keeps links in a list instead of Postgres. Used only where the database isn't what the test checks (ADR 0021).
- **End-to-end test**: a test that goes through every layer: an HTTP request in, a row in Postgres, a redirect out.
- **Body size limit**: the most bytes the server reads from a request. `POST /shorten` stops at 4 KB so nobody can send a huge body to use up memory.
- **testcontainers**: a library that starts real Postgres and Redis containers for tests.
- **TDD (test-driven development)**: write the test first, watch it fail, then write the code that makes it pass.

**Circuit breaker.** After a dependency fails, the app skips calls for a short time before trying again.

**Lease.** A temporary claim that expires even when its owner crashes.
