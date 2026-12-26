package main

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// redisBreaker shares one cooldown across the cache, limiter and health probe.
// Never trip on an ordinary miss or a script that Redis hasn't loaded yet.
type redisBreaker struct{ until atomic.Int64 }

var errCoolingDown = errors.New("redis connection cooling down")

func (b *redisBreaker) Allow() error {
	if time.Now().UnixNano() < b.until.Load() {
		return errCoolingDown
	}
	return nil
}

func (b *redisBreaker) ReportResult(err error) {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return
	}
	var reply redis.Error
	if errors.As(err, &reply) {
		return
	}
	now := time.Now()
	last := b.until.Load()
	if last <= now.UnixNano() && b.until.CompareAndSwap(last, now.Add(250*time.Millisecond).UnixNano()) {
		slog.Warn("redis transport failed, pausing requests for 250ms")
	}
}
