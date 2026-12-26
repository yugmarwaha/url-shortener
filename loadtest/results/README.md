# Local audit on December 26, 2026

These are individual runs on one Apple M4 laptop with 10 logical CPUs and 24 GB of memory. Go 1.27.4 and k6 2.4.0 ran natively on macOS. PostgreSQL 17 and Redis 7.4 used OrbStack port forwarding. All data was synthetic. k6 and unrelated jobs shared the host. These observations do not establish production capacity or isolate the effect of each change.

## Replay

Build the two binaries from the revision in the table. Run from the project root with the current harness. For example, to compare the current server with the original one without changing the checkout, use a temporary directory.

```sh
mkdir -p bin
before=$(mktemp -d)
git archive bf23518 | tar -x -C "$before"
(cd "$before" && go build -o server ./cmd/server)
go build -o bin/seed ./cmd/seed
go build -o bin/server ./cmd/server
python3 loadtest/audit.py "$before/server" bin/seed --seconds 10 --rates 5000 --failure
python3 loadtest/audit.py bin/server bin/seed --seconds 10 --rates 5000 --failure
python3 loadtest/audit.py bin/server bin/seed -n 4 --verify
python3 loadtest/report.py loadtest/results/*.jsonl
```

Every JSONL file uses a fresh stack. Rows are sequential. Each run starts at 1,000 requests/s for three seconds with empty caches. A warm row reuses that state. It can still see first-time misses. All steps below use 10 seconds unless specified. The outage cycle lasts 18 seconds. A stopped row follows the cycle and can reuse local entries. Restart starts Redis empty. The probe measures the time until the first successful health poll, including Docker startup. It does not measure full cache recovery.

| Files without extension | Server | Arguments and notes |
|---|---|---|
| bfail, bfail2, b3, base.9Vfh | bf23518 | `--rates 5000 --failure`. Only b3 completed every phase. bfail2 lost the Redis port on restart. Its partial rows precede the restart. The other incomplete runs stopped at the screen. |
| bmix, bred | bf23518 | Default staircase with `--mix mixed` and redirect only, respectively. Both stopped early. |
| new.m2is, new.lYKw | 1ad10d7 | `--rates 5000 --failure`. The second stopped before the outage. |
| scale.1, scale.2, scale.4 | 1ea2436 | `-n` from suffix. Steps of 5,000 up to 50,000, stopped by the screen. |
| probes.txt | various | Four independent service objects sharing one Postgres pool and Redis client. `go test -v ./internal/cache -run TestReplicaFill` at 51085c0 and d6d5bfd. Each Get includes 10 ms artificial delay. Then the 4-process verification at 1ea2436 with the 74b2ff8 harness, Redis up then down. The last section profiles the in-memory benchmark at 1ad10d7 with `go test ./internal/shortener -bench Resolve -benchmem -cpuprofile=cpu.out` and `go tool pprof -top -nodecount=8 cpu.out`. |

Early b-prefixed files without `actual_rps` only measured completions per scheduled second. Use the report for comparable hit fractions. The original harness divided hits by cache events, which included failed writes. The histogram includes all server redirects. Its interpolated percentiles have limited precision. The later host-load guard can stop replays sooner. The historical Notion runs used a different topology, durations, VU limits and request sequence.

## What changed

For the paired single-process redirect tests b3 and new.m2is, 5,000 was the requested rate. Both used the same ranks and initial 100,000 links. These are separate runs on a shared laptop. The baseline cycle overlapped a small integration test. The second updated attempt stopped at 4,941.3 requests/s in the warm phase. The table describes the two completed sequences only.

| Phase | Before and after completions per scheduled second | Client p99 in ms | Drops | SELECTs per scheduled second |
|---|---|---|---|---|
| Warm | 4,957.2 → 5,000 | 8.77 → 1.65 | 430 → 0 | 1,603.1 → 1,615.9 |
| Stop and restart | 4,696 → 5,000.06 | 100.68 → 1.24 | 5,473 → 0 | 2,178.2 → 550.4 |
| Stopped | 4,804.4 → 4,942.5 | 24.14 → 2.52 | 1,957 → 575 | 4,745.7 → 540.4 |
| Restart | 4,964.2 → 5,000.1 | 42.22 → 1.36 | 359 → 0 | 1,787.9 → 448 |

Both cycles returned the expected 302 and Location on every completed request. The first successful health poll came 0.766 s and 0.473 s after requesting restart. The updated stopped run still dropped work. Its 89.1% local hit share depends on reuse of earlier requests. A cold process cannot count on that protection.

Four concurrent service lookups took four reads before coordination and one after. Cold wall time went from 21.06 to 15.66 ms. After expiry, it rose from 12.34 to 15.84 ms. The extra wait is a real cost. This is one sample per condition, with 10 ms injected per database call. The cache-only microbenchmark measures Go lookup overhead without HTTP, Redis or SQL.

At 10,000 offered redirects/s one process delivered 9,979.5/s with 174 drops and 12.22 ms client p99. At 15,000 it delivered 13,844.5/s and dropped 11,438 iterations. Server p99 was 17.13 ms and client p99 was 31.73 ms. Sampled k6 CPU reached 258.6% versus 105.7% for the app. This is saturation despite acceptable p99 on completed traffic. Two and four processes saw 19 and 2 invalid responses at 5,000 during high host load. Those runs cannot isolate the effect of replica count. The staircase stopped before 20,000, 30,000 or 50,000.

## Repeat with a smaller generator budget

The control files use the server at 1ea2436 and harness at 74b2ff8. Run `--seconds 10 --rates 5000 --client-cpus 2 -n N` with each process count. All three returned the correct status and Location for every completed request. Host load also fell between series, so the difference cannot be attributed to the scheduler setting alone.

| File | Processes | Actual redirects/s | Client p99 ms | Server p99 ms | Drops | Peak combined app RSS KiB |
|---|---|---|---|---|---|---|
| control1 | 1 | 4,998.9 | 2.85 | 1.97 | 10 | 36,688 |
| control2 | 2 | 4,999.8 | 1.73 | 1.42 | 0 | 69,216 |
| control4 | 4 | 4,999.4 | 4.55 | 2.43 | 0 | 121,312 |

The generator sends directly to each process. This checks the cost of additional processes at a common load. It does not establish a scaling factor or include a proxy.

## Mixed workload for one minute

Run `--mix mixed --rates 5000 --seconds 60` with k6 on four scheduler threads. The current server ran first. The baseline ran after the replica control series. Neither run met the five-minute duration in ADR 0002. These compare observed end-to-end behavior under different background loads. They cannot attribute the entire change to the application.

| File and revision | Actual requests/s | Client redirect p50, p95, p99 ms | Server p99 ms | Invalid | Dropped | SELECT/s |
|---|---|---|---|---|---|---|
| base60 at bf23518 | 4,935.6 | 0.229, 2.096, 36.27 | 37.93 | 0 | 3,832 | 944.75 |
| mixed60 at 1ea2436 | 4,990.6 | 0.073, 1.260, 5.20 | 3.22 | 0 | 563 | 954.02 |

The updated server handled 296,443 redirects and 2,994 creates. Positive hit share stayed near 81% in both runs. The updated server recorded 1,500 cache error events even with Redis running. A slow operation can trigger the 250 ms cooldown and shift traffic to Postgres. Keep an eye on the fallback panel before changing timeouts.

A separate mixed staircase (`mixsteps`, 1ea2436, `--mix mixed --seconds 10`) delivered 9,958.0 requests/s at 10,000 offered. At 15,000 it reached 14,798.3 requests/s with zero invalid responses but dropped 1,991 iterations. It stopped before 20,000. These are short screening runs.
