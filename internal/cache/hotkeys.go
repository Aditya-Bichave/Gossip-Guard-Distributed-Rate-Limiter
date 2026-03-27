package cache

import (
	"sort"
	"sync"
	"time"
)

type HotKey struct {
	Key      string    `json:"key"`
	Hits     uint64    `json:"hits"`
	LastSeen time.Time `json:"last_seen"`
}

type HotKeyTracker struct {
	mu     sync.Mutex
	counts map[string]*HotKey
}

func NewHotKeyTracker() *HotKeyTracker {
	return &HotKeyTracker{
		counts: make(map[string]*HotKey),
	}
}

func (h *HotKeyTracker) Observe(key string, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()

	item, ok := h.counts[key]
	if !ok {
		item = &HotKey{Key: key}
		h.counts[key] = item
	}
	item.Hits++
	item.LastSeen = now.UTC()
}

func (h *HotKeyTracker) Top(n int) []HotKey {
	h.mu.Lock()
	defer h.mu.Unlock()

	items := make([]HotKey, 0, len(h.counts))
	for _, v := range h.counts {
		items = append(items, *v)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Hits == items[j].Hits {
			return items[i].LastSeen.After(items[j].LastSeen)
		}
		return items[i].Hits > items[j].Hits
	})
	if n > len(items) {
		n = len(items)
	}
	return items[:n]
}
