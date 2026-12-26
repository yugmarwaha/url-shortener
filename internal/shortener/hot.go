package shortener

import (
	"sync/atomic"
	"time"
)

// Only immutable URLs enter this table. A collision replaces one slot.
// Always compare the full ID, even if two IDs map to the same slot.
type hotTable [32768]atomic.Pointer[hotLink]
type hotLink struct {
	id    uint64
	url   string
	until time.Time
}

func WithHotCache() Option {
	return func(s *Service) { s.hot = new(hotTable) }
}

func (h *hotTable) get(id uint64) (string, bool) {
	if h != nil {
		if v := h[id%uint64(len(h))].Load(); v != nil && v.id == id && time.Now().Before(v.until) {
			return v.url, true
		}
	}
	return "", false
}

func (h *hotTable) put(id uint64, url string) {
	if h != nil {
		h[id%uint64(len(h))].Store(&hotLink{id, url, time.Now().Add(time.Minute)})
	}
}
