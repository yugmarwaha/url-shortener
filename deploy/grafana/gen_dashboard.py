# Generates dashboards/shortener.json. Run from the repo root:
#   python3 deploy/grafana/gen_dashboard.py deploy/grafana/dashboards/shortener.json
import json, sys
DS = {"type": "prometheus", "uid": "prometheus"}
panels, pid = [], 0
def panel(title, desc, targets, unit, x, y, w=12, h=8, thresholds=None, extra=None):
    global pid; pid += 1
    p = {"id": pid, "type": "timeseries", "title": title, "description": desc, "datasource": DS,
         "gridPos": {"x": x, "y": y, "w": w, "h": h},
         "fieldConfig": {"defaults": {"unit": unit, "custom": {"lineWidth": 2, "fillOpacity": 5}}, "overrides": []},
         "options": {"legend": {"displayMode": "table", "placement": "bottom", "calcs": ["lastNotNull", "max"]}, "tooltip": {"mode": "multi"}},
         "targets": [{"refId": chr(65+i), "datasource": DS, "expr": e, "legendFormat": l} for i, (e, l) in enumerate(targets)]}
    if thresholds:
        p["fieldConfig"]["defaults"]["thresholds"] = {"mode": "absolute", "steps": [{"color": "green", "value": None}, {"color": "red", "value": thresholds}]}
        p["fieldConfig"]["defaults"]["custom"]["thresholdsStyle"] = {"mode": "line"}
    if extra: p["fieldConfig"]["defaults"].update(extra)
    panels.append(p)
R = '[$__rate_interval]'
q = lambda pct, sel: f'histogram_quantile({pct}, sum by (le) (rate(http_request_duration_seconds_bucket{{{sel}}}{R})))'
redirect = 'route="GET /{code}"'
panel("Requests per second", "Every HTTP request, split by route pattern and status code.",
      [(f'sum by (route, status) (rate(http_requests_total{R}))', "{{route}} {{status}}")], "reqps", 0, 0)
panel("Server error rate", "Share of requests that returned 5xx. The SLO allows under 0.1% (ADR 0002).",
      [(f'(sum(rate(http_requests_total{{status=~"5.."}}{R})) or vector(0)) / sum(rate(http_requests_total{R}))', "5xx share")], "percentunit", 12, 0, thresholds=0.001)
panels[-1]["fieldConfig"]["defaults"]["min"] = 0
panels[-1]["fieldConfig"]["defaults"]["custom"]["axisSoftMax"] = 0.01
panel("Redirect latency", "GET /{code}. The red line is the SLO: p99 under 50 ms.",
      [(q(0.5, redirect), "p50"), (q(0.95, redirect), "p95"), (q(0.99, redirect), "p99")], "s", 0, 8, thresholds=0.05)
panel("Create latency", "POST /shorten.",
      [(q(0.5, 'route="POST /shorten"'), "p50"), (q(0.99, 'route="POST /shorten"'), "p99")], "s", 12, 8)
panel("Postgres queries per second", "Queries the app sent, by SQL command. With a working cache, select falls far below redirects per second.",
      [(f'sum by (op) (rate(db_query_duration_seconds_count{R}))', "{{op}}")], "reqps", 0, 16)
panel("Postgres query latency (p99)", "Time from sending a query to getting its result, measured in the app.",
      [(f'histogram_quantile(0.99, sum by (le, op) (rate(db_query_duration_seconds_bucket{R})))', "{{op}}")], "s", 12, 16)
panel("Connection pool", "Postgres connections. If acquired reaches max, requests start to wait (ADR 0017).",
      [("db_pool_acquired_conns", "in use"), ("db_pool_idle_conns", "idle"), ("db_pool_max_conns", "max")], "short", 0, 24)
panel("Pool waits per second", "Times a request found every connection busy and had to wait. Should stay at 0.",
      [(f'rate(db_pool_empty_acquire_total{R})', "waits")], "short", 12, 24)
panel("App CPU", "CPU cores the app process uses. 1.0 means one full core.",
      [(f'rate(process_cpu_seconds_total{{job="shortener"}}{R})', "cores")], "short", 0, 32)
panel("Goroutines and memory", "Goroutines are Go's lightweight threads. Memory is the process's resident memory.",
      [("go_goroutines", "goroutines"), ('process_resident_memory_bytes{job="shortener"} / 1e6', "memory (MB)")], "short", 12, 32)
panel("Cache results per second", "Every redirect lookup: hit, negative_hit (cached not-found), local_hit (in memory), miss (may wait for a peer), error (Redis failed), above_max_id (rejected before any lookup).",
      [(f'sum by (result) (rate(cache_requests_total{R}))', "{{result}}")], "reqps", 0, 40)
panel("Cache hit ratio", "Share of redirect requests answered locally or by Redis. Includes cached negatives.",
      [(f'sum(rate(cache_requests_total{{result=~"local_hit|hit|negative_hit"}}{R})) / sum(rate(http_requests_total{{route="GET /{{code}}"}}{R}))', "hit ratio")], "percentunit", 12, 40)
panels[-1]["fieldConfig"]["defaults"]["min"] = 0
panels[-1]["fieldConfig"]["defaults"]["max"] = 1
panel("Rate limiter decisions per second", "allowed and limited are checked against Redis. allowlisted skip the check. fallback_allowed and fallback_limited use local quotas.",
      [(f'sum by (route, result) (rate(rate_limit_decisions_total{R}))', "{{route}} {{result}}")], "reqps", 0, 48, w=24)
panel("Pool use by replica", "Sustained use above 90% can delay queries.",
      [('db_pool_acquired_conns / db_pool_max_conns', "{{instance}}")], "percentunit", 0, 56, thresholds=0.9)
panel("Redis failures and local decisions", "Cache errors include writes. Fallback decisions count requests using local quotas.",
      [(f'sum by (instance) (rate(cache_requests_total{{result="error"}}{R}))', "errors {{instance}}"),
       (f'sum by (instance) (rate(rate_limit_decisions_total{{result=~"fallback_.*"}}{R}))', "local decisions {{instance}}")], "reqps", 12, 56)
dash = {"uid": "shortener", "title": "URL shortener", "schemaVersion": 39, "version": 1, "editable": True,
        "refresh": "5s", "time": {"from": "now-15m", "to": "now"}, "timezone": "browser", "tags": ["shortener"], "panels": panels}
json.dump(dash, open(sys.argv[1], "w"), indent=2); open(sys.argv[1], "a").write("\n")
