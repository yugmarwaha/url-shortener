package metrics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMiddlewareLabelsByRoutePattern(t *testing.T) {
	m := New()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com", http.StatusFound)
	})
	h := m.Middleware(mux)

	for _, path := range []string{"/aaaaaaa", "/bbbbbbb", "/ccccccc"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/nope", nil))

	// Three different codes share one series: the pattern, not the path.
	if got := testutil.ToFloat64(m.requests.WithLabelValues("GET /{code}", "GET", "302")); got != 3 {
		t.Errorf(`requests{route="GET /{code}",status="302"} = %v, want 3`, got)
	}
	if got := testutil.ToFloat64(m.requests.WithLabelValues("unmatched", "POST", "405")); got != 1 {
		t.Errorf(`requests{route="unmatched",method="POST",status="405"} = %v, want 1`, got)
	}
	if n := testutil.CollectAndCount(m.requests); n != 2 {
		t.Errorf("request series = %d, want 2", n)
	}
}

func TestHandlerServesMetrics(t *testing.T) {
	m := New()
	m.Middleware(http.NotFoundHandler()).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body, _ := io.ReadAll(rec.Body)
	for _, want := range []string{"http_requests_total", "http_request_duration_seconds_bucket", "go_goroutines"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("/metrics output has no %q", want)
		}
	}
}

func TestSQLCommand(t *testing.T) {
	cases := map[string]string{
		"INSERT INTO links (long_url) VALUES ($1)": "insert",
		"  SELECT long_url FROM links":             "select",
		"":                                         "unknown",
	}
	for sql, want := range cases {
		if got := sqlCommand(sql); got != want {
			t.Errorf("sqlCommand(%q) = %q, want %q", sql, got, want)
		}
	}
}

func TestMethodCardinality(t *testing.T) {
	m := New()
	h := m.Middleware(http.NotFoundHandler())
	for _, method := range []string{"CUSTOMA", "CUSTOMB"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, "/secret", nil))
	}
	if testutil.CollectAndCount(m.requests) != 1 || testutil.CollectAndCount(m.requestDuration) != 1 {
		t.Fatal("client-defined methods created new series")
	}
}
