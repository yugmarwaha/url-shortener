package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/yugmarwaha/url-shortener/internal/store"
	"github.com/yugmarwaha/url-shortener/internal/testdb"
)

func TestCreateThenGet(t *testing.T) {
	s := store.New(testdb.New(t))
	ctx := context.Background()

	id1, err := s.Create(ctx, "https://example.com/a")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	id2, err := s.Create(ctx, "https://example.com/a")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id1 == id2 {
		t.Errorf("same URL twice got the same id %d, want new id each time (ADR 0007)", id1)
	}

	got, err := s.Get(ctx, id1)
	if err != nil {
		t.Fatalf("Get(%d): %v", id1, err)
	}
	if got != "https://example.com/a" {
		t.Errorf("Get(%d) = %q", id1, got)
	}
}

func TestGetMissing(t *testing.T) {
	s := store.New(testdb.New(t))
	if _, err := s.Get(context.Background(), 999); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Get(999) error = %v, want ErrNotFound", err)
	}
}

func TestDatabaseRejectsTooLongURL(t *testing.T) {
	s := store.New(testdb.New(t))
	long := "https://example.com/" + strings.Repeat("a", 2048)
	if _, err := s.Create(context.Background(), long); err == nil {
		t.Errorf("Create with %d chars succeeded, want CHECK constraint error", len(long))
	}
}
