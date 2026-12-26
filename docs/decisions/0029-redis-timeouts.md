# 0029. Pause Redis calls after a transport failure

Accepted. Replaces the timeout settings in ADR 0025.

Disabling command retries still leaves five dial attempts in go-redis v9.23.0. Set one dial attempt and a 20 ms budget per dial, pool wait, read and write. These separate budgets can add up. After a transport error, pause calls for 250 ms per process and log once. Keep counting failures in metrics. Cache misses and Redis error replies do not trigger the pause.

A transient slowdown may temporarily shift load to Postgres and local quotas. Health can stay degraded during the pause. This setting assumes a nearby Redis server.
