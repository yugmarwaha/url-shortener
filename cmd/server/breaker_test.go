package main

import (
	"context"
	"github.com/redis/go-redis/v9"
	"io"
	"testing"
)

func TestBreaker(t *testing.T) {
	var b redisBreaker
	for _, err := range []error{nil, redis.Nil, context.Canceled, context.DeadlineExceeded} {
		b.ReportResult(err)
		if b.Allow() != nil {
			t.Fatalf("tripped on %v", err)
		}
	}
	b.ReportResult(io.EOF)
	if b.Allow() == nil {
		t.Fatal("transport failure ignored")
	}
	b.until.Store(1)
	if b.Allow() != nil {
		t.Fatal("still blocked after cooldown")
	}
}
