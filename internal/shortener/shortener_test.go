package shortener

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/yugmarwaha/url-shortener/internal/shortcode"
	"github.com/yugmarwaha/url-shortener/internal/store"
)

// memStore keeps links in a slice. It is only for checking validation and
// wiring here; the real Postgres store has its own integration tests.
type memStore struct{ urls []string }

func (m *memStore) Create(_ context.Context, u string) (uint64, error) {
	m.urls = append(m.urls, u)
	return uint64(len(m.urls)), nil
}

func (m *memStore) MaxID(context.Context) (uint64, error) {
	return uint64(len(m.urls)), nil
}

func (m *memStore) Get(_ context.Context, id uint64) (string, error) {
	if id == 0 || id > uint64(len(m.urls)) {
		return "", store.ErrNotFound
	}
	return m.urls[id-1], nil
}

func newService(t *testing.T) *Service {
	t.Helper()
	enc, err := shortcode.New([]byte("test-key-0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	svc, err := New(&memStore{}, enc, "http://sho.rt")
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func TestShortenThenResolve(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	link, err := svc.Shorten(ctx, "https://example.com/page?q=1")
	if err != nil {
		t.Fatalf("Shorten: %v", err)
	}
	if link.ShortURL != "http://sho.rt/"+link.Code {
		t.Errorf("ShortURL = %q, want base URL + code %q", link.ShortURL, link.Code)
	}
	got, err := svc.Resolve(ctx, link.Code)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != "https://example.com/page?q=1" {
		t.Errorf("Resolve = %q", got)
	}
}

func TestShortenRejectsInvalidURLs(t *testing.T) {
	svc := newService(t)
	bad := map[string]string{
		"empty":         "",
		"no scheme":     "example.com",
		"ftp":           "ftp://example.com/file",
		"javascript":    "javascript:alert(1)",
		"no host":       "https:///path",
		"own host":      "http://sho.rt/abc1234",
		"own host caps": "https://SHO.RT/abc1234",
		"too long":      "https://example.com/" + strings.Repeat("a", MaxURLLength),
	}
	for name, u := range bad {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.Shorten(context.Background(), u); !errors.Is(err, ErrInvalidURL) {
				t.Errorf("Shorten(%q) error = %v, want ErrInvalidURL", u, err)
			}
		})
	}
}

func TestResolveUnknownCodes(t *testing.T) {
	svc := newService(t)
	for _, code := range []string{"TJtnPXf", "bad", "!!!!!!!"} {
		if _, err := svc.Resolve(context.Background(), code); !errors.Is(err, ErrNotFound) {
			t.Errorf("Resolve(%q) error = %v, want ErrNotFound", code, err)
		}
	}
}

func TestHotLinks(t *testing.T) {
	svc := newService(t)
	WithHotCache()(svc)
	ctx := context.Background()
	link, err := svc.Shorten(ctx, "https://example.com/test")
	if err != nil {
		t.Fatal(err)
	}
	var result string
	svc.observe = func(s string) { result = s }
	for range 2 {
		if url, err := svc.Resolve(ctx, link.Code); err != nil || url != "https://example.com/test" {
			t.Fatalf("%q %v", url, err)
		}
	}
	if result != LocalHit {
		t.Fatal(result)
	}
	svc.hot.put(1+uint64(len(svc.hot)), "https://example.com/other")
	if _, ok := svc.hot.get(1); ok {
		t.Fatal("collision")
	}
	svc.hot[1].Store(&hotLink{id: 1, url: "expired"})
	if _, ok := svc.hot.get(1); ok {
		t.Fatal("expired")
	}
}

func BenchmarkResolve(b *testing.B) {
	enc, _ := shortcode.New([]byte("test-key-0123456789abcdef"))
	for _, hot := range []bool{false, true} {
		name := "memoryStore"
		if hot {
			name = "hot"
		}
		b.Run(name, func(b *testing.B) {
			svc, _ := New(&memStore{}, enc, "http://sho.rt")
			if hot {
				WithHotCache()(svc)
			}
			ctx := context.Background()
			link, _ := svc.Shorten(ctx, "https://example.com/test")
			for b.Loop() {
				if _, err := svc.Resolve(ctx, link.Code); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
