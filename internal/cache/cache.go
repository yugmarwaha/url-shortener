// Package cache stores resolved links in Redis (ADR 0008). The shortener
// package decides when to read and write it; this package only talks to Redis.
package cache

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yugmarwaha/url-shortener/internal/shortener"
)

const (
	// LinkTTL is how long a found link stays cached.
	LinkTTL = 24 * time.Hour
	// NotFoundTTL is how long a "no such link" answer stays cached.
	NotFoundTTL = 60 * time.Second

	// notFoundValue marks a cached miss. It can't be a real URL, because
	// every stored URL starts with http.
	notFoundValue = "-"
)

// Redis is a shortener.Cache backed by Redis.
type Redis struct {
	rdb *redis.Client
}

// New returns a Redis cache that uses rdb.
func New(rdb *redis.Client) *Redis {
	return &Redis{rdb: rdb}
}

func key(id uint64) string {
	return "link:" + strconv.FormatUint(id, 10)
}

// Get returns the cached entry for id, or shortener.ErrCacheMiss.
func (c *Redis) Get(ctx context.Context, id uint64) (shortener.CacheEntry, error) {
	v, err := c.rdb.Get(ctx, key(id)).Result()
	switch {
	case errors.Is(err, redis.Nil):
		return shortener.CacheEntry{}, shortener.ErrCacheMiss
	case err != nil:
		return shortener.CacheEntry{}, err
	case v == notFoundValue:
		return shortener.CacheEntry{NotFound: true}, nil
	}
	return shortener.CacheEntry{URL: v}, nil
}

// Set caches longURL for id for LinkTTL.
func (c *Redis) Set(ctx context.Context, id uint64, longURL string) error {
	return c.rdb.Set(ctx, key(id), longURL, LinkTTL).Err()
}

// SetNotFound caches that id has no link, for NotFoundTTL.
func (c *Redis) SetNotFound(ctx context.Context, id uint64) error {
	// A concurrent insert may already have published its URL.
	return c.rdb.SetNX(ctx, key(id), notFoundValue, NotFoundTTL).Err()
}

// An expired owner must never release a newer owner's lease. Let Redis
// expire it. Checking the value and claiming the fill take one round trip.
var claim = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if value then return value end
if redis.call('SET', KEYS[2], '1', 'NX', 'PX', 50) then return '' end
return false
`)

// AwaitFill returns ErrCacheMiss to the first loader or after a bounded wait.
func (c *Redis) AwaitFill(ctx context.Context, id uint64) (shortener.CacheEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, 35*time.Millisecond)
	defer cancel()
	k := key(id)
	v, err := claim.Run(ctx, c.rdb, []string{k, "fill:" + k}).Text()
	if err == nil {
		if v == "" {
			return shortener.CacheEntry{}, shortener.ErrCacheMiss
		}
		if v == notFoundValue {
			return shortener.CacheEntry{NotFound: true}, nil
		}
		return shortener.CacheEntry{URL: v}, nil
	}
	if !errors.Is(err, redis.Nil) {
		return shortener.CacheEntry{}, err
	}
	for _, delay := range []time.Duration{1, 2, 4, 4, 4, 4, 4, 4, 4} {
		select {
		case <-ctx.Done():
			return shortener.CacheEntry{}, shortener.ErrCacheMiss
		case <-time.After(delay * time.Millisecond):
		}
		entry, err := c.Get(ctx, id)
		if !errors.Is(err, shortener.ErrCacheMiss) {
			return entry, err
		}
	}
	return shortener.CacheEntry{}, shortener.ErrCacheMiss
}
