// Package ratelimit limits requests per client IP with a token bucket stored
// in Redis (ADR 0010, ADR 0015, ADR 0026).
package ratelimit

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/maphash"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Rule is one token bucket: Rate tokens per second, holding at most Burst.
type Rule struct {
	Rate  float64
	Burst int
}

// Decision outcomes passed to the observer.
const (
	Allowed         = "allowed"
	Limited         = "limited"
	Allowlisted     = "allowlisted"
	Error           = "error"
	FallbackAllowed = "fallback_allowed"
	FallbackLimited = "fallback_limited"
)

// bucketScript refills, checks, and spends in one atomic step, so two
// requests can never both take the last token. It reads Redis's clock, not
// the app's, so every app instance agrees on the time.
//
// KEYS[1] = bucket key. ARGV[1] = rate per second. ARGV[2] = burst.
// Returns {allowed (1 or 0), seconds until a token is available}.
var bucketScript = redis.NewScript(`
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local t = redis.call('TIME')
local now = tonumber(t[1]) + tonumber(t[2]) / 1000000

local state = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(state[1])
local ts = tonumber(state[2])
if tokens == nil then
  tokens = burst
  ts = now
end
tokens = math.min(burst, tokens + (now - ts) * rate)

local allowed = 0
local wait = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
else
  wait = (1 - tokens) / rate
end

redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
redis.call('EXPIRE', KEYS[1], math.ceil(burst / rate) + 1)
return {allowed, tostring(wait)}
`)

// Limiter applies Rules per route and client IP.
type Limiter struct {
	local     map[string]*localTable
	seed      maphash.Seed
	rdb       *redis.Client
	rules     map[string]Rule
	allowlist []netip.Prefix
	observe   func(route, result string)
}

// New returns a Limiter. rules maps a route name to its bucket. observe, if
// not nil, is called with the route name and one of the decision outcomes.
func New(rdb *redis.Client, rules map[string]Rule, allowlist []netip.Prefix, observe func(route, result string)) *Limiter {
	if observe == nil {
		observe = func(string, string) {}
	}
	return &Limiter{rdb: rdb, rules: rules, allowlist: allowlist, observe: observe}
}

// WithLocalFallback enables per-process enforcement on Redis errors.
// Configure it once before registering handlers. Collisions share a quota.
func (l *Limiter) WithLocalFallback() *Limiter {
	l.seed = maphash.MakeSeed()
	l.local = make(map[string]*localTable, len(l.rules))
	for route := range l.rules {
		l.local[route] = new(localTable)
	}
	return l
}

type localTable [16384]localBucket
type localBucket struct {
	sync.Mutex
	at     time.Time
	tokens float64
}

func (b *localBucket) spend(rule Rule) (bool, time.Duration) {
	b.Lock()
	defer b.Unlock()
	now := time.Now()
	if b.at.IsZero() {
		b.tokens = float64(rule.Burst)
	} else {
		b.tokens = math.Min(float64(rule.Burst), b.tokens+now.Sub(b.at).Seconds()*rule.Rate)
	}
	b.at = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration(math.Ceil((1 - b.tokens) / rule.Rate * float64(time.Second)))
}

// Allow spends one token from the bucket at key. It returns whether the
// request may go ahead, and if not, how long until a token is available.
func (l *Limiter) Allow(ctx context.Context, key string, rule Rule) (bool, time.Duration, error) {
	res, err := bucketScript.Run(ctx, l.rdb, []string{key}, rule.Rate, rule.Burst).Slice()
	if err != nil {
		return false, 0, err
	}
	if len(res) != 2 {
		return false, 0, fmt.Errorf("ratelimit: unexpected script reply %v", res)
	}
	allowed, _ := res[0].(int64)
	waitS, _ := strconv.ParseFloat(fmt.Sprint(res[1]), 64)
	return allowed == 1, time.Duration(waitS * float64(time.Second)), nil
}

// Wrap limits next with the rule for route. Requests from allowlisted IPs
// skip the limiter. Redis errors use the configured fallback.
func (l *Limiter) Wrap(route string, next http.Handler) http.Handler {
	rule, ok := l.rules[route]
	if !ok {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, err := clientIP(r)
		if err != nil {
			l.observe(route, Error)
			next.ServeHTTP(w, r)
			return
		}
		if l.allowlisted(ip) {
			l.observe(route, Allowlisted)
			next.ServeHTTP(w, r)
			return
		}

		key := "rl:" + route + ":" + ip.String()
		allowed, wait, err := l.Allow(r.Context(), key, rule)
		yes, no := Allowed, Limited
		if err != nil {
			table := l.local[route]
			if table == nil {
				l.observe(route, Error)
				next.ServeHTTP(w, r)
				return
			}
			yes, no = FallbackAllowed, FallbackLimited
			allowed, wait = table[maphash.String(l.seed, key)%uint64(len(table))].spend(rule)
		}
		if !allowed {
			l.observe(route, no)
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{"error": "rate limit exceeded"})
		} else {
			l.observe(route, yes)
			next.ServeHTTP(w, r)
		}
	})
}

func (l *Limiter) allowlisted(ip netip.Addr) bool {
	for _, p := range l.allowlist {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// clientIP uses the TCP peer address. It ignores X-Forwarded-For, which any
// client can set to dodge the limiter. Behind a trusted proxy, read the
// proxy's header instead.
func clientIP(r *http.Request) (netip.Addr, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}, err
	}
	ip, err := netip.ParseAddr(host)
	return ip.Unmap(), err
}

// ParseAllowlist parses a comma-separated list of IPs and CIDR ranges, such
// as "127.0.0.1,192.168.0.0/16". An empty string gives an empty list.
func ParseAllowlist(s string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "/") {
			p, err := netip.ParsePrefix(part)
			if err != nil {
				return nil, fmt.Errorf("ratelimit: bad allowlist entry %q: %w", part, err)
			}
			out = append(out, p.Masked())
			continue
		}
		ip, err := netip.ParseAddr(part)
		if err != nil {
			return nil, fmt.Errorf("ratelimit: bad allowlist entry %q: %w", part, err)
		}
		out = append(out, netip.PrefixFrom(ip.Unmap(), ip.Unmap().BitLen()))
	}
	return out, nil
}
