// Package store reads and writes links in Postgres.
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound reports that no link has the given ID.
var ErrNotFound = errors.New("store: link not found")

// Store is the Postgres-backed link table.
type Store struct {
	db *pgxpool.Pool
}

// New returns a Store that uses db.
func New(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// Create saves longURL and returns its new ID from the table's sequence.
func (s *Store) Create(ctx context.Context, longURL string) (uint64, error) {
	var id int64
	err := s.db.QueryRow(ctx,
		`INSERT INTO links (long_url) VALUES ($1) RETURNING id`, longURL,
	).Scan(&id)
	return uint64(id), err
}

// Get returns the long URL for id, or ErrNotFound.
func (s *Store) Get(ctx context.Context, id uint64) (string, error) {
	var longURL string
	err := s.db.QueryRow(ctx,
		`SELECT long_url FROM links WHERE id = $1`, int64(id),
	).Scan(&longURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return longURL, err
}

// MaxID returns the largest link ID, or 0 if the table is empty.
func (s *Store) MaxID(ctx context.Context) (uint64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `SELECT COALESCE(max(id), 0) FROM links`).Scan(&id)
	return uint64(id), err
}

// Delete removes the link with id and reports whether it existed. Only tests
// use it today: v1 has no delete endpoint (ADR 0005).
func (s *Store) Delete(ctx context.Context, id uint64) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM links WHERE id = $1`, int64(id))
	return tag.RowsAffected() == 1, err
}
