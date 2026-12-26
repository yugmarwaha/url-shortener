// Package metrics records numbers about the running service for Prometheus
// (ADR 0012, ADR 0022): HTTP traffic, Postgres query time, and pool usage.
package metrics

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// latencyBuckets are the histogram bucket upper bounds in seconds. They start
// at 0.1 ms because Postgres primary-key lookups take under 0.5 ms (ADR 0024),
// and they are dense below 50 ms because the SLO is p99 under 50 ms (ADR 0002).
var latencyBuckets = []float64{
	0.0001, 0.00025, 0.0005, 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5,
}

// Metrics owns a registry and the collectors in it.
type Metrics struct {
	registry        *prometheus.Registry
	requests        *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	queryDuration   *prometheus.HistogramVec
	cacheResults    *prometheus.CounterVec
	rateLimit       *prometheus.CounterVec
}

// New returns Metrics with Go runtime and process collectors registered.
func New() *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "HTTP requests by route pattern, method, and status code.",
		}, []string{"route", "method", "status"}),
		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency by route pattern and method.",
			Buckets: latencyBuckets,
		}, []string{"route", "method"}),
		queryDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Postgres query latency by SQL command.",
			Buckets: latencyBuckets,
		}, []string{"op"}),
		cacheResults: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "cache_requests_total",
			Help: "Redirect lookups by outcome: local_hit, hit, negative_hit, miss, error, or above_max_id.",
		}, []string{"result"}),
		rateLimit: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "rate_limit_decisions_total",
			Help: "Rate limiter decisions by route and result: allowed, limited, allowlisted, fallback_allowed, fallback_limited, or error.",
		}, []string{"route", "result"}),
	}
	m.registry.MustRegister(
		m.requests,
		m.requestDuration,
		m.queryDuration,
		m.cacheResults,
		m.rateLimit,
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return m
}

// Handler serves the metrics in Prometheus text format.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

// Middleware counts and times every request. The route label is the mux
// pattern, such as "GET /{code}", never the raw path: one label value per
// short code would create millions of series.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		route := r.Pattern // set by http.ServeMux after it matches
		if route == "" {
			route = "unmatched"
		}
		// HTTP method tokens come from the client. Bound unmatched traffic too.
		method := r.Method
		switch method {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodOptions, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodConnect, http.MethodTrace:
		default:
			method = "OTHER"
		}
		m.requests.WithLabelValues(route, method, strconv.Itoa(rec.status)).Inc()
		m.requestDuration.WithLabelValues(route, method).Observe(time.Since(start).Seconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// CacheResult counts one redirect lookup outcome. Pass it to
// shortener.WithCacheObserver.
func (m *Metrics) CacheResult(result string) {
	m.cacheResults.WithLabelValues(result).Inc()
}

// RateLimitDecision counts one rate limiter decision. Pass it to ratelimit.New.
func (m *Metrics) RateLimitDecision(route, result string) {
	m.rateLimit.WithLabelValues(route, result).Inc()
}

// QueryTracer returns a pgx tracer that times every query. Set it on
// pgxpool.Config.ConnConfig.Tracer before the pool opens.
func (m *Metrics) QueryTracer() pgx.QueryTracer {
	return &queryTracer{hist: m.queryDuration}
}

type queryTracer struct {
	hist *prometheus.HistogramVec
}

type queryStartKey struct{}

type queryStart struct {
	op string
	at time.Time
}

func (t *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, queryStartKey{}, queryStart{op: sqlCommand(data.SQL), at: time.Now()})
}

func (t *queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	if s, ok := ctx.Value(queryStartKey{}).(queryStart); ok {
		t.hist.WithLabelValues(s.op).Observe(time.Since(s.at).Seconds())
	}
}

// sqlCommand returns the first word of a statement, such as "select", so the
// op label has a handful of values.
func sqlCommand(sql string) string {
	fields := strings.Fields(sql)
	if len(fields) == 0 {
		return "unknown"
	}
	return strings.ToLower(fields[0])
}

// RegisterPool reports the pool's connection counts on every scrape.
func (m *Metrics) RegisterPool(pool *pgxpool.Pool) {
	stat := func(f func(*pgxpool.Stat) float64) func() float64 {
		return func() float64 { return f(pool.Stat()) }
	}
	m.registry.MustRegister(
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "db_pool_acquired_conns",
			Help: "Connections currently in use.",
		}, stat(func(s *pgxpool.Stat) float64 { return float64(s.AcquiredConns()) })),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "db_pool_idle_conns",
			Help: "Open connections waiting for work.",
		}, stat(func(s *pgxpool.Stat) float64 { return float64(s.IdleConns()) })),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "db_pool_max_conns",
			Help: "Largest number of connections the pool may open.",
		}, stat(func(s *pgxpool.Stat) float64 { return float64(s.MaxConns()) })),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "db_pool_empty_acquire_total",
			Help: "Times a request had to wait because every connection was in use.",
		}, stat(func(s *pgxpool.Stat) float64 { return float64(s.EmptyAcquireCount()) })),
	)
}
