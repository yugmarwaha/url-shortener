// Package shortener is the core of the service: it validates URLs, stores
// them, and turns IDs into codes and back. HTTP and caching sit outside it.
package shortener

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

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
}

// Service shortens and resolves links.
type Service struct {
	store   Store
	encoder *shortcode.Encoder
	baseURL *url.URL
}

// New returns a Service. baseURL is the public address short links start with,
// for example http://localhost:8080.
func New(st Store, enc *shortcode.Encoder, baseURL string) (*Service, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("shortener: bad base URL %q", baseURL)
	}
	return &Service{store: st, encoder: enc, baseURL: u}, nil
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
	code, err := s.encoder.Encode(id)
	if err != nil {
		return Link{}, err
	}
	return Link{Code: code, ShortURL: s.baseURL.JoinPath(code).String()}, nil
}

// Resolve returns the long URL for code, or ErrNotFound.
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	id, err := s.encoder.Decode(code)
	if err != nil {
		return "", ErrNotFound
	}
	longURL, err := s.store.Get(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return "", ErrNotFound
	}
	return longURL, err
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
