// Command seed inserts test links for load tests and writes their codes to a
// file, one per line. It talks to Postgres directly, so seeding 100,000 links
// takes seconds instead of 100,000 HTTP requests.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"

	"github.com/yugmarwaha/url-shortener/internal/shortcode"
)

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	n := flag.Int("n", 100_000, "number of links to insert")
	out := flag.String("out", "loadtest/data/codes.txt", "file to write codes to")
	flag.Parse()

	databaseURL := os.Getenv("DATABASE_URL")
	key := os.Getenv("SHORTCODE_KEY")
	if databaseURL == "" || key == "" {
		return errors.New("DATABASE_URL and SHORTCODE_KEY are required")
	}
	enc, err := shortcode.New([]byte(key))
	if err != nil {
		return err
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, `
		INSERT INTO links (long_url)
		SELECT 'https://example.com/seed/' || g FROM generate_series(1, $1) AS g
		RETURNING id`, *n)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}

	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, id := range ids {
		code, err := enc.Encode(uint64(id))
		if err != nil {
			return err
		}
		fmt.Fprintln(w, code)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	slog.Info("seeded", "links", len(ids), "codes_file", *out)
	return nil
}
