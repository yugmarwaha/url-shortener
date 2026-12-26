// Command server runs the URL shortener HTTP service.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/yugmarwaha/url-shortener/internal/cache"
	"github.com/yugmarwaha/url-shortener/internal/httpapi"
	"github.com/yugmarwaha/url-shortener/internal/metrics"
	"github.com/yugmarwaha/url-shortener/internal/ratelimit"
	"github.com/yugmarwaha/url-shortener/internal/shortcode"
	"github.com/yugmarwaha/url-shortener/internal/shortener"
	"github.com/yugmarwaha/url-shortener/internal/store"
	"github.com/yugmarwaha/url-shortener/migrations"
)

const (
	// maxDBConns is the Postgres pool size (ADR 0017).
	maxDBConns = 20

	// Redis must fail fast so a dead cache costs milliseconds, not seconds,
	// before the request falls back to Postgres (ADR 0009, ADR 0025).
	redisDialTimeout = 20 * time.Millisecond
	redisIOTimeout   = 20 * time.Millisecond

	// maxIDRefresh is how often the service rereads the largest link ID.
	maxIDRefresh = time.Second
)

// rateLimits are the per-IP token buckets (ADR 0015).
var rateLimits = map[string]ratelimit.Rule{
	httpapi.RouteShorten:  {Rate: 10.0 / 60, Burst: 20}, // 10 per minute
	httpapi.RouteRedirect: {Rate: 100, Burst: 200},
}

type config struct {
	addr         string
	allowlist    string
	baseURL      string
	databaseURL  string
	redisURL     string
	shortcodeKey string
}

func loadConfig() (config, error) {
	cfg := config{
		addr:         getenv("ADDR", ":8080"),
		allowlist:    os.Getenv("RATE_LIMIT_ALLOWLIST"),
		baseURL:      getenv("BASE_URL", "http://localhost:8080"),
		databaseURL:  os.Getenv("DATABASE_URL"),
		redisURL:     os.Getenv("REDIS_URL"),
		shortcodeKey: os.Getenv("SHORTCODE_KEY"),
	}
	if cfg.databaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if cfg.redisURL == "" {
		return cfg, errors.New("REDIS_URL is required")
	}
	// No default key: a default would end up in real use, and changing the key
	// later breaks every link (ADR 0018).
	if cfg.shortcodeKey == "" {
		return cfg, errors.New("SHORTCODE_KEY is required")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	enc, err := shortcode.New([]byte(cfg.shortcodeKey))
	if err != nil {
		return err
	}
	allowlist, err := ratelimit.ParseAllowlist(cfg.allowlist)
	if err != nil {
		return err
	}

	if err := migrations.Up(cfg.databaseURL); err != nil {
		return err
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.databaseURL)
	if err != nil {
		return err
	}
	poolCfg.MaxConns = maxDBConns
	m := metrics.New()
	poolCfg.ConnConfig.Tracer = m.QueryTracer()
	db, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return err
	}
	defer db.Close()
	m.RegisterPool(db)

	redisOpts, err := redis.ParseURL(cfg.redisURL)
	if err != nil {
		return err
	}
	redisOpts.DialTimeout = redisDialTimeout
	redisOpts.DialerRetries = 1
	redisOpts.PoolTimeout = redisIOTimeout
	redisOpts.Limiter = new(redisBreaker)
	redisOpts.ReadTimeout = redisIOTimeout
	redisOpts.WriteTimeout = redisIOTimeout
	redisOpts.MaxRetries = -1 // no retries: fall back to Postgres instead
	rdb := redis.NewClient(redisOpts)
	defer rdb.Close()

	svc, err := shortener.New(store.New(db), enc, cfg.baseURL,
		shortener.WithReplicas(),
		shortener.WithHotCache(),
		shortener.WithCache(cache.New(rdb)),
		shortener.WithCacheObserver(m.CacheResult),
	)
	if err != nil {
		return err
	}
	if err := svc.RefreshMaxID(ctx); err != nil {
		return err
	}
	go refreshMaxID(ctx, svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler(db, rdb))
	mux.Handle("GET /metrics", m.Handler())
	limiter := ratelimit.New(rdb, rateLimits, allowlist, m.RateLimitDecision).WithLocalFallback()
	httpapi.Routes(mux, svc, limiter.Wrap)

	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           m.Middleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	// Let in-flight requests finish before exiting.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// refreshMaxID rereads the largest link ID every maxIDRefresh until ctx ends.
func refreshMaxID(ctx context.Context, svc *shortener.Service) {
	t := time.NewTicker(maxIDRefresh)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := svc.RefreshMaxID(ctx); err != nil {
				slog.Warn("refresh max id", "err", err)
			}
		}
	}
}

// healthHandler reports whether Postgres and Redis are reachable.
func healthHandler(db *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		status := map[string]string{"postgres": "ok", "redis": "ok"}
		code := http.StatusOK
		if err := db.Ping(ctx); err != nil {
			status["postgres"] = err.Error()
			code = http.StatusServiceUnavailable
		}
		if err := rdb.Ping(ctx).Err(); err != nil {
			status["redis"] = err.Error()
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(status)
	}
}
