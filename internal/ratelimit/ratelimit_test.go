package ratelimit_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yugmarwaha/url-shortener/internal/ratelimit"
	"github.com/yugmarwaha/url-shortener/internal/testdb"
)

var ok = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

func send(h http.Handler, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/x", nil)
	req.RemoteAddr = ip + ":40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBurstThenLimited(t *testing.T) {
	l := ratelimit.New(testdb.NewRedis(t), map[string]ratelimit.Rule{"r": {Rate: 1, Burst: 3}}, nil, nil)
	h := l.Wrap("r", ok)

	for i := range 3 {
		if code := send(h, "10.0.0.1").Code; code != http.StatusOK {
			t.Fatalf("request %d: status %d, want 200 (within burst)", i+1, code)
		}
	}
	rec := send(h, "10.0.0.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request 4: status %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want \"1\"", got)
	}
	var body map[string]string
	json.NewDecoder(rec.Body).Decode(&body)
	if body["error"] == "" {
		t.Errorf("429 body has no error message")
	}
}

func TestTokensRefill(t *testing.T) {
	l := ratelimit.New(testdb.NewRedis(t), map[string]ratelimit.Rule{"r": {Rate: 20, Burst: 1}}, nil, nil)
	h := l.Wrap("r", ok)

	if send(h, "10.0.0.1").Code != http.StatusOK {
		t.Fatal("first request limited")
	}
	if send(h, "10.0.0.1").Code != http.StatusTooManyRequests {
		t.Fatal("second request allowed, want limited")
	}
	time.Sleep(80 * time.Millisecond) // 20 tokens/s refills one token in 50 ms
	if code := send(h, "10.0.0.1").Code; code != http.StatusOK {
		t.Errorf("after refill: status %d, want 200", code)
	}
}

func TestEachIPHasItsOwnBucket(t *testing.T) {
	l := ratelimit.New(testdb.NewRedis(t), map[string]ratelimit.Rule{"r": {Rate: 0.01, Burst: 1}}, nil, nil)
	h := l.Wrap("r", ok)

	send(h, "10.0.0.1")
	if send(h, "10.0.0.1").Code != http.StatusTooManyRequests {
		t.Fatal("10.0.0.1 not limited")
	}
	if code := send(h, "10.0.0.2").Code; code != http.StatusOK {
		t.Errorf("10.0.0.2: status %d, want 200", code)
	}
}

// 100 requests arrive at once for a bucket of 10. The Lua script runs
// atomically, so exactly 10 get through.
func TestConcurrentRequestsCannotOverspend(t *testing.T) {
	l := ratelimit.New(testdb.NewRedis(t), map[string]ratelimit.Rule{"r": {Rate: 0.001, Burst: 10}}, nil, nil)
	h := l.Wrap("r", ok)

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if send(h, "10.0.0.1").Code == http.StatusOK {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if n := allowed.Load(); n != 10 {
		t.Errorf("allowed %d of 100 concurrent requests, want exactly 10", n)
	}
}

func TestAllowlistSkipsLimiter(t *testing.T) {
	allow, err := ratelimit.ParseAllowlist("192.168.0.0/16, 10.0.0.9")
	if err != nil {
		t.Fatal(err)
	}
	var results []string
	l := ratelimit.New(testdb.NewRedis(t), map[string]ratelimit.Rule{"r": {Rate: 0.01, Burst: 1}}, allow,
		func(_, result string) { results = append(results, result) })
	h := l.Wrap("r", ok)

	for _, ip := range []string{"192.168.5.5", "10.0.0.9"} {
		for range 5 {
			if code := send(h, ip).Code; code != http.StatusOK {
				t.Fatalf("%s: status %d, want 200 (allowlisted)", ip, code)
			}
		}
	}
	for _, r := range results {
		if r != ratelimit.Allowlisted {
			t.Fatalf("results = %v, want only %q", results, ratelimit.Allowlisted)
		}
	}
}

func TestBrokenRedisFailsOpen(t *testing.T) {
	dead := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: 100 * time.Millisecond})
	t.Cleanup(func() { dead.Close() })
	var results []string
	l := ratelimit.New(dead, map[string]ratelimit.Rule{"r": {Rate: 0.01, Burst: 1}}, nil,
		func(_, result string) { results = append(results, result) })
	h := l.Wrap("r", ok)

	for range 3 {
		if code := send(h, "10.0.0.1").Code; code != http.StatusOK {
			t.Fatalf("status %d with Redis down, want 200 (fail open)", code)
		}
	}
	if len(results) != 3 || results[0] != ratelimit.Error {
		t.Errorf("results = %v, want 3 errors", results)
	}
}

func TestParseAllowlistRejectsGarbage(t *testing.T) {
	if _, err := ratelimit.ParseAllowlist("not-an-ip"); err == nil {
		t.Error("ParseAllowlist(\"not-an-ip\") succeeded, want error")
	}
	if got, err := ratelimit.ParseAllowlist(""); err != nil || len(got) != 0 {
		t.Errorf("ParseAllowlist(\"\") = %v, %v; want empty, nil", got, err)
	}
}

func TestUnknownRouteIsNotLimited(t *testing.T) {
	l := ratelimit.New(redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"}), nil, nil, nil)
	if code := send(l.Wrap("nope", ok), "10.0.0.1").Code; code != http.StatusOK {
		t.Errorf("status %d, want 200", code)
	}
}

func TestLocalFallbackBoundsBurst(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	rdb.Close()
	var results []string
	l := ratelimit.New(rdb, map[string]ratelimit.Rule{"r": {Rate: 0.01, Burst: 1}}, nil, func(_, result string) { results = append(results, result) }).WithLocalFallback()
	h := l.Wrap("r", ok)
	if send(h, "10.0.0.1").Code != 200 {
		t.Fatal("first request denied")
	}
	w := send(h, "10.0.0.1")
	if w.Code != 429 || w.Header().Get("Retry-After") == "" || results[0] != ratelimit.FallbackAllowed || results[1] != ratelimit.FallbackLimited {
		t.Fatalf("%v %v", w, results)
	}
}

func TestConcurrentFallback(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	rdb.Close()
	rule := ratelimit.Rule{Rate: .01, Burst: 10}
	allow, err := ratelimit.ParseAllowlist("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	limiter := ratelimit.New(rdb, map[string]ratelimit.Rule{"read": rule, "write": rule}, allow, nil).WithLocalFallback()
	read := limiter.Wrap("read", ok)
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			switch code := send(read, "10.0.0.1").Code; code {
			case 200:
				accepted.Add(1)
			case 429:
			default:
				t.Errorf("unexpected status %d", code)
			}
		})
	}
	wg.Wait()
	if accepted.Load() != 10 {
		t.Fatalf("accepted %d, want 10", accepted.Load())
	}
	if send(limiter.Wrap("write", ok), "10.0.0.1").Code != 200 {
		t.Fatal("quotas leaked across routes")
	}
	for range 12 {
		if send(read, "127.0.0.1").Code != 200 {
			t.Fatal("allowlist lost during outage")
		}
	}
}
