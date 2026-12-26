// Package shortener is the core of the service: it validates URLs, stores
// them, turns IDs into codes and back, and decides when to use the cache
// (ADR 0008). HTTP sits outside it, and the cache is reached through an
// interface.
package shortener

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/yugmarwaha/url-shortener/internal/shortcode"
	"github.com/yugmarwaha/url-shortener/internal/store"
)

// MaxURLLength is the longest URL accepted (ADR 0014).
const MaxURLLength = 2048

// ErrInvalidURL reports a URL that fails validation. Errors wrapping it say why.
var ErrInvalidURL = errors.New("invalid url")

// ErrNotFound reports a code that does not resolve to a link.
var ErrNotFound = errors.New("link not found")

// Store is the storage the service needs.
type Store interface {
	Create(ctx context.Context, longURL string) (uint64, error)
	Get(ctx context.Context, id uint64) (string, error)
	MaxID(ctx context.Context) (uint64, error)
}

// ErrCacheMiss is what a Cache returns when it has no entry for an ID.
var ErrCacheMiss = errors.New("cache miss")

// CacheEntry is a cached answer: either a URL, or "this ID has no link".
type CacheEntry struct {
	URL      string
	NotFound bool
}

// Cache is the cache the service needs. internal/cache implements it with Redis.
type Cache interface {
	Get(ctx context.Context, id uint64) (CacheEntry, error)
	Set(ctx context.Context, id uint64, longURL string) error
	SetNotFound(ctx context.Context, id uint64) error
}

// FillCoordinator lets a process wait briefly for another replica's read.
type FillCoordinator interface {
	AwaitFill(context.Context, uint64) (CacheEntry, error)
}

// Cache results passed to the observer set by WithCacheObserver.
const (
	LocalHit         = "local_hit"
	CacheHit         = "hit"
	CacheNegativeHit = "negative_hit"
	CacheMiss        = "miss"
	CacheError       = "error"
	AboveMaxID       = "above_max_id"
)

// lookupTimeout bounds a database lookup shared by singleflight. It is not
// tied to any one request, so one caller giving up doesn't fail the others.
const lookupTimeout = 2 * time.Second

// Service shortens and resolves links.
type Service struct {
	store   Store
	encoder *shortcode.Encoder
	baseURL *url.URL

	hot      *hotTable
	replicas bool
	cache    Cache
	observe  func(result string)
	lookups  singleflight.Group
	maxID    atomic.Uint64
}

// Option configures a Service.
type Option func(*Service)

// WithReplicas checks for newer committed links and publishes new URLs.
func WithReplicas() Option {
	return func(s *Service) { s.replicas = true }
}

// WithCache makes Resolve read through c.
func WithCache(c Cache) Option {
	return func(s *Service) { s.cache = c }
}

// WithCacheObserver calls f with one of the Cache* result names, or
// AboveMaxID, on every Resolve.
func WithCacheObserver(f func(result string)) Option {
	return func(s *Service) { s.observe = f }
}

// New returns a Service. baseURL is the public address short links start with,
// for example http://localhost:8080. Call RefreshMaxID before serving traffic.
func New(st Store, enc *shortcode.Encoder, baseURL string, opts ...Option) (*Service, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("shortener: bad base URL %q", baseURL)
	}
	s := &Service{store: st, encoder: enc, baseURL: u, observe: func(string) {}}
	for _, opt := range opts {
		opt(s)
	}
	return s, nil
}

// RefreshMaxID reads the largest link ID from the store. Resolve rejects any
// ID above it after a fresh check in replica mode (ADR 0028). Run it on a short
// interval so links created by other instances become visible.
func (s *Service) RefreshMaxID(ctx context.Context) error {
	id, err := s.store.MaxID(ctx)
	if err != nil {
		return err
	}
	s.raiseMaxID(id)
	return nil
}

func (s *Service) raiseMaxID(id uint64) {
	for {
		cur := s.maxID.Load()
		if id <= cur || s.maxID.CompareAndSwap(cur, id) {
			return
		}
	}
}

// Link is a created short link.
type Link struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
}

// Shorten validates longURL, stores it, and returns its short link.
func (s *Service) Shorten(ctx context.Context, longURL string) (Link, error) {
	if err := s.validate(longURL); err != nil {
		return Link{}, err
	}
	id, err := s.store.Create(ctx, longURL)
	if err != nil {
		return Link{}, err
	}
	s.raiseMaxID(id)
	if s.replicas && s.cache != nil {
		if err := s.cache.Set(ctx, id, longURL); err != nil {
			s.observe(CacheError)
		}
	}
	code, err := s.encoder.Encode(id)
	if err != nil {
		return Link{}, err
	}
	return Link{Code: code, ShortURL: s.baseURL.JoinPath(code).String()}, nil
}

// Resolve returns the long URL for code, or ErrNotFound.
//
// Order of checks: decode the code, reject IDs above the known maximum, read
// the cache, then read Postgres once per ID no matter how many requests are
// waiting for it. A broken cache is skipped, never fatal (ADR 0009).
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	id, err := s.encoder.Decode(code)
	if err != nil {
		return "", ErrNotFound
	}
	// Random or guessed codes decode to IDs far above any real one. Not
	// cached: the ID may exist on another instance within a refresh interval.
	if id > s.maxID.Load() && s.replicas {
		// Sequences can skip IDs. Guessing a fixed lookahead would lose links.
		if err := s.RefreshMaxID(ctx); err != nil {
			return "", err
		}
	}
	if id > s.maxID.Load() {
		s.observe(AboveMaxID)
		return "", ErrNotFound
	}

	if url, ok := s.hot.get(id); ok {
		s.observe(LocalHit)
		return url, nil
	}
	miss := false
	if s.cache != nil {
		entry, err := s.cache.Get(ctx, id)
		switch {
		case err == nil && entry.NotFound:
			s.observe(CacheNegativeHit)
			return "", ErrNotFound
		case err == nil:
			s.hot.put(id, entry.URL)
			s.observe(CacheHit)
			return entry.URL, nil
		case errors.Is(err, ErrCacheMiss):
			miss = true
			s.observe(CacheMiss)
		default:
			s.observe(CacheError)
		}
	}

	v, err, _ := s.lookups.Do(strconv.FormatUint(id, 10), func() (any, error) {
		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lookupTimeout)
		defer cancel()
		if coordinator, ok := s.cache.(FillCoordinator); ok && miss && s.replicas {
			entry, err := coordinator.AwaitFill(lctx, id)
			if err == nil {
				if entry.NotFound {
					return "", ErrNotFound
				}
				return entry.URL, nil
			}
			if !errors.Is(err, ErrCacheMiss) {
				s.observe(CacheError)
			}
		}
		return s.lookup(lctx, id)
	})
	if err != nil {
		return "", err
	}
	url := v.(string)
	s.hot.put(id, url)
	return url, nil
}

// lookup reads id from the store and caches the answer, found or not.
func (s *Service) lookup(ctx context.Context, id uint64) (string, error) {
	longURL, err := s.store.Get(ctx, id)
	switch {
	case errors.Is(err, store.ErrNotFound):
		if s.cache != nil {
			if err := s.cache.SetNotFound(ctx, id); err != nil {
				s.observe(CacheError)
			}
		}
		return "", ErrNotFound
	case err != nil:
		return "", err
	}
	if s.cache != nil {
		if err := s.cache.Set(ctx, id, longURL); err != nil {
			s.observe(CacheError)
		}
	}
	return longURL, nil
}

// validate applies ADR 0014. It never fetches the URL.
func (s *Service) validate(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w: url is required", ErrInvalidURL)
	}
	if len(raw) > MaxURLLength {
		return fmt.Errorf("%w: longer than %d characters", ErrInvalidURL, MaxURLLength)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: cannot parse", ErrInvalidURL)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: scheme must be http or https", ErrInvalidURL)
	}
	if u.Hostname() == "" {
		return fmt.Errorf("%w: missing host", ErrInvalidURL)
	}
	if strings.EqualFold(u.Hostname(), s.baseURL.Hostname()) {
		return fmt.Errorf("%w: cannot shorten a link to this service", ErrInvalidURL)
	}
	return nil
}
