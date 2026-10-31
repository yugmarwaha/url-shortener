package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yugmarwaha/url-shortener/internal/httpapi"
	"github.com/yugmarwaha/url-shortener/internal/shortcode"
	"github.com/yugmarwaha/url-shortener/internal/shortener"
	"github.com/yugmarwaha/url-shortener/internal/store"
	"github.com/yugmarwaha/url-shortener/internal/testdb"
)

// End to end against a real Postgres: HTTP in, row in the table, redirect out.
func TestShortenAndRedirect(t *testing.T) {
	enc, err := shortcode.New([]byte("test-key-0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	svc, err := shortener.New(store.New(testdb.New(t)), enc, "http://sho.rt")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	httpapi.Routes(mux, svc, nil)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse // inspect the redirect instead of following it
	}}

	post := func(body string) *http.Response {
		t.Helper()
		resp, err := client.Post(srv.URL+"/shorten", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	get := func(path string) *http.Response {
		t.Helper()
		resp, err := client.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	resp := post(`{"url": "https://example.com/hello"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201", resp.StatusCode)
	}
	var link shortener.Link
	json.NewDecoder(resp.Body).Decode(&link)
	resp.Body.Close()
	if len(link.Code) != shortcode.Length {
		t.Fatalf("code = %q, want %d chars", link.Code, shortcode.Length)
	}

	resp = get("/" + link.Code)
	if resp.StatusCode != http.StatusFound {
		t.Errorf("GET status = %d, want 302", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "https://example.com/hello" {
		t.Errorf("Location = %q", loc)
	}

	cases := []struct {
		name   string
		resp   *http.Response
		status int
	}{
		{"invalid url", post(`{"url": "ftp://x"}`), http.StatusBadRequest},
		{"not json", post(`hello`), http.StatusBadRequest},
		{"body too large", post(`{"url": "` + strings.Repeat("a", 5000) + `"}`), http.StatusBadRequest},
		{"unknown code", get("/zzzzzzz"), http.StatusNotFound},
		{"malformed code", get("/abc"), http.StatusNotFound},
	}
	for _, c := range cases {
		if c.resp.StatusCode != c.status {
			t.Errorf("%s: status = %d, want %d", c.name, c.resp.StatusCode, c.status)
		}
		var body map[string]string
		json.NewDecoder(c.resp.Body).Decode(&body)
		c.resp.Body.Close()
		if body["error"] == "" {
			t.Errorf("%s: no error message in body", c.name)
		}
	}
}
