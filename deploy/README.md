# deploy

Config files that Compose mounts into the Prometheus and Grafana containers.

| Path | Contents |
|---|---|
| `prometheus/prometheus.yml` | Scrapes `app:8080/metrics` every 5 seconds |
| `grafana/provisioning/datasources/prometheus.yml` | Adds Prometheus as the default data source, with uid `prometheus` |
| `grafana/provisioning/dashboards/dashboards.yml` | Loads every dashboard file in `/var/lib/grafana/dashboards` |
| `grafana/dashboards/shortener.json` | The "URL shortener" dashboard. Generated. Do not edit by hand. |
| `grafana/gen_dashboard.py` | Writes `shortener.json` |

## Change the dashboard

1. Edit `grafana/gen_dashboard.py`.
2. From the repo root, run:

	```bash
	python3 deploy/grafana/gen_dashboard.py deploy/grafana/dashboards/shortener.json
	```

3. Wait about 10 seconds. Grafana reloads the file on its own.

## Dashboard panels

| Panel | Query uses | Watch for |
|---|---|---|
| Requests per second | `http_requests_total` | Throughput by route and status |
| Server error rate | `http_requests_total` | Above the red line at 0.1% fails the SLO |
| Redirect latency | `http_request_duration_seconds` | p99 above the red line at 50 ms fails the SLO |
| Create latency | `http_request_duration_seconds` | p50 and p99 for `POST /shorten` |
| Postgres queries per second | `db_query_duration_seconds` | `select` should fall far below redirects once the cache exists |
| Postgres query latency (p99) | `db_query_duration_seconds` | Database slowdown |
| Connection pool | `db_pool_*_conns` | In use reaching max means requests wait |
| Pool waits per second | `db_pool_empty_acquire_total` | Should stay at 0 under steady load |
| App CPU | `process_cpu_seconds_total` | 1.0 is one full core |
| Goroutines and memory | `go_goroutines`, `process_resident_memory_bytes` | Steady growth means a leak |
| Cache results per second | `cache_requests_total` | `miss` and `error` should be small next to `hit` |
| Cache hit ratio | `cache_requests_total` | Share of redirects answered from local or Redis cache |
| Rate limiter decisions per second | `rate_limit_decisions_total` | `limited` rising during an attack, `fallback_.*` during Redis failures |

Grafana runs with anonymous admin access and no login form. That is safe only on your own machine.

## Check alerts

`prometheus/alerts.yml` defines five alerts. `prometheus/alerts.test.yml` checks pending, firing and recovered states. See [RUNBOOK.md](RUNBOOK.md) for response steps. The dashboard shows pool use and Redis failures by replica.

```sh
cd deploy/prometheus
promtool check config prometheus.yml
promtool test rules alerts.test.yml
```
