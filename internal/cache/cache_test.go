package cache_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yugmarwaha/url-shortener/internal/cache"
	"github.com/yugmarwaha/url-shortener/internal/shortcode"
	"github.com/yugmarwaha/url-shortener/internal/shortener"
	"github.com/yugmarwaha/url-shortener/internal/store"
	"github.com/yugmarwaha/url-shortener/internal/testdb"
)

// countingStore wraps the real Postgres store and counts Get calls, so tests
// can see exactly how many lookups reached the database.
type countingStore struct {
	*store.Store
	gets  atomic.Int64
	delay time.Duration
}

func (c *countingStore) Get(ctx context.Context, id uint64) (string, error) {
	c.gets.Add(1)
	time.Sleep(c.delay)
	return c.Store.Get(ctx, id)
}

type fixture struct {
	svc     *shortener.Service
	store   *countingStore
	enc     *shortcode.Encoder
	results map[string]int
	mu      sync.Mutex
}

func newFixture(t *testing.T, rdb *redis.Client) *fixture {
	t.Helper()
	enc, err := shortcode.New([]byte("test-key-0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{
		store:   &countingStore{Store: store.New(testdb.New(t))},
		enc:     enc,
		results: map[string]int{},
	}
	f.svc, err = shortener.New(f.store, enc, "http://sho.rt",
		shortener.WithCache(cache.New(rdb)),
		shortener.WithCacheObserver(func(r string) {
			f.mu.Lock()
			f.results[r]++
			f.mu.Unlock()
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) code(t *testing.T, id uint64) string {
	t.Helper()
	c, err := f.enc.Encode(id)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSecondResolveIsServedFromCache(t *testing.T) {
	f := newFixture(t, testdb.NewRedis(t))
	ctx := context.Background()
	link, err := f.svc.Shorten(ctx, "https://example.com/a")
	if err != nil {
		t.Fatal(err)
	}

	for range 3 {
		got, err := f.svc.Resolve(ctx, link.Code)
		if err != nil || got != "https://example.com/a" {
			t.Fatalf("Resolve = %q, %v", got, err)
		}
	}
	if n := f.store.gets.Load(); n != 1 {
		t.Errorf("Postgres lookups = %d, want 1", n)
	}
	if f.results[shortener.CacheMiss] != 1 || f.results[shortener.CacheHit] != 2 {
		t.Errorf("cache results = %v, want 1 miss and 2 hits", f.results)
	}
}

func TestMissingLinkIsCachedAsNotFound(t *testing.T) {
	f := newFixture(t, testdb.NewRedis(t))
	ctx := context.Background()
	// IDs 1 and 2 exist; then 1 disappears, leaving a gap below the max ID.
	if _, err := f.svc.Shorten(ctx, "https://example.com/1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Shorten(ctx, "https://example.com/2"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Store.Delete(ctx, 1); err != nil {
		t.Fatal(err)
	}

	for range 3 {
		if _, err := f.svc.Resolve(ctx, f.code(t, 1)); !errors.Is(err, shortener.ErrNotFound) {
			t.Fatalf("Resolve error = %v, want ErrNotFound", err)
		}
	}
	if n := f.store.gets.Load(); n != 1 {
		t.Errorf("Postgres lookups = %d, want 1", n)
	}
	if f.results[shortener.CacheNegativeHit] != 2 {
		t.Errorf("cache results = %v, want 2 negative hits", f.results)
	}
}

func TestIDsAboveMaxSkipCacheAndDatabase(t *testing.T) {
	f := newFixture(t, testdb.NewRedis(t))
	ctx := context.Background()
	if _, err := f.svc.Shorten(ctx, "https://example.com/a"); err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.Resolve(ctx, f.code(t, 1_000_000)); !errors.Is(err, shortener.ErrNotFound) {
		t.Fatalf("Resolve error = %v, want ErrNotFound", err)
	}
	if n := f.store.gets.Load(); n != 0 {
		t.Errorf("Postgres lookups = %d, want 0", n)
	}
	if f.results[shortener.AboveMaxID] != 1 || f.results[shortener.CacheMiss] != 0 {
		t.Errorf("cache results = %v, want 1 above_max_id and no cache read", f.results)
	}
}

func TestConcurrentMissesShareOneQuery(t *testing.T) {
	f := newFixture(t, testdb.NewRedis(t))
	ctx := context.Background()
	link, err := f.svc.Shorten(ctx, "https://example.com/viral")
	if err != nil {
		t.Fatal(err)
	}
	f.store.delay = 100 * time.Millisecond // keep the first query in flight

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if got, err := f.svc.Resolve(ctx, link.Code); err != nil || got != "https://example.com/viral" {
				t.Errorf("Resolve = %q, %v", got, err)
			}
		})
	}
	wg.Wait()
	if n := f.store.gets.Load(); n != 1 {
		t.Errorf("Postgres lookups for 50 concurrent misses = %d, want 1", n)
	}
}

func TestBrokenRedisFallsBackToPostgres(t *testing.T) {
	// Nothing listens on port 1, so every Redis call fails at once.
	dead := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: 100 * time.Millisecond})
	t.Cleanup(func() { dead.Close() })
	f := newFixture(t, dead)
	ctx := context.Background()
	link, err := f.svc.Shorten(ctx, "https://example.com/a")
	if err != nil {
		t.Fatal(err)
	}

	got, err := f.svc.Resolve(ctx, link.Code)
	if err != nil || got != "https://example.com/a" {
		t.Fatalf("Resolve with Redis down = %q, %v; want the URL from Postgres", got, err)
	}
	if f.results[shortener.CacheError] == 0 {
		t.Errorf("cache results = %v, want an error recorded", f.results)
	}
}

// Keep the query in flight long enough for all four independent services
// to observe the same empty key. Include the delay in the reported time.
func TestReplicaFill(t *testing.T) {
	ctx := context.Background()
	rdb := testdb.NewRedis(t)
	f := newFixture(t, rdb)
	link, err := f.svc.Shorten(ctx, "https://example.com/hot")
	if err != nil {
		t.Fatal(err)
	}
	f.store.delay = 10 * time.Millisecond
	var replicas []*shortener.Service
	for range 4 {
		s, err := shortener.New(f.store, f.enc, "http://sho.rt", shortener.WithReplicas(), shortener.WithCache(cache.New(rdb)))
		if err != nil {
			t.Fatal(err)
		}
		if err = s.RefreshMaxID(ctx); err != nil {
			t.Fatal(err)
		}
		replicas = append(replicas, s)
	}
	for _, phase := range []string{"cold", "expiry"} {
		if phase == "expiry" {
			if !rdb.PExpire(ctx, "link:1", time.Millisecond).Val() {
				t.Fatal("missing hot key")
			}
			time.Sleep(60 * time.Millisecond)
		}
		f.store.gets.Store(0)
		start := time.Now()
		var wg sync.WaitGroup
		for _, s := range replicas {
			wg.Go(func() {
				if got, err := s.Resolve(ctx, link.Code); err != nil || got != "https://example.com/hot" {
					t.Errorf("got %q, %v", got, err)
				}
			})
		}
		wg.Wait()
		if f.store.gets.Load() != 1 {
			t.Errorf("expected one query, got %d", f.store.gets.Load())
		}
		t.Logf("%s queries=%d wall=%v", phase, f.store.gets.Load(), time.Since(start))
	}
}

func TestImmediateReplicaRead(t *testing.T) {
	ctx := context.Background()
	rdb := testdb.NewRedis(t)
	f := newFixture(t, rdb)
	c := cache.New(rdb)
	instance := func() *shortener.Service {
		s, err := shortener.New(f.store, f.enc, "http://sho.rt", shortener.WithReplicas(), shortener.WithCache(c))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	writer, reader := instance(), instance()
	for _, id := range []uint64{1, 2} {
		if id == 2 {
			rdb.Close()
		}
		link, err := writer.Shorten(ctx, "https://example.com/new")
		if err != nil {
			t.Fatal(err)
		}
		if id == 1 {
			if err := c.SetNotFound(ctx, id); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := reader.Resolve(ctx, link.Code); err != nil || got != "https://example.com/new" {
			t.Fatalf("id %d got %q %v", id, got, err)
		}
	}
}

func TestAbandonedFill(t *testing.T) {
	c := cache.New(testdb.NewRedis(t))
	for range 2 {
		start := time.Now()
		_, err := c.AwaitFill(context.Background(), 7)
		if !errors.Is(err, shortener.ErrCacheMiss) || time.Since(start) > time.Second {
			t.Fatalf("unbounded or failed fill: %v", err)
		}
	}
}
