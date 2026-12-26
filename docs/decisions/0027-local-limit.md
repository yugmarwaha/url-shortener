# 0027. Bound requests during Redis outages

Accepted. Replaces the server's fail-open policy in ADR 0009.

The server falls back to 16,384 token buckets per route. A process-random hash maps a peer to one bucket. This caps memory even when every request comes from a different IP. The Go library keeps the old default for callers without this option.

Collisions can throttle unrelated peers. Each process starts with its own full burst and refills independently. A client reaching four replicas can get four quotas during a full outage. Intermittent failures can spend both Redis and local tokens. Recovery resumes the Redis quota without merging state. Allowlisted traffic bypasses both.
