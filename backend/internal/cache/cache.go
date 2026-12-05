package cache

import (
	"context"
	"sync"
	"time"
)

type entry struct {
	url       string
	expiresAt time.Time
}

// Cache is a small in-memory TTL cache that is safe for concurrent use.
// It lives inside the Go process, so it is cleared when the app restarts.
type Cache struct {
	mu         sync.RWMutex
	items      map[string]entry
	maxEntries int
}

func New(maxEntries int) *Cache {
	if maxEntries < 1 {
		maxEntries = 1
	}
	return &Cache{items: make(map[string]entry), maxEntries: maxEntries}
}

// Get returns the cached URL if it exists and has not expired.
func (c *Cache) Get(_ context.Context, code string) (string, bool) {
	c.mu.RLock()
	e, ok := c.items[code]
	c.mu.RUnlock()
	if !ok {
		return "", false
	}
	if time.Now().After(e.expiresAt) {
		c.mu.Lock()
		// Re-check: another goroutine may have refreshed it in the meantime.
		if cur, still := c.items[code]; still && time.Now().After(cur.expiresAt) {
			delete(c.items, code)
		}
		c.mu.Unlock()
		return "", false
	}
	return e.url, true
}

func (c *Cache) Set(_ context.Context, code, url string, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.items[code]; !exists && len(c.items) >= c.maxEntries {
		c.evictLocked(now)
	}
	c.items[code] = entry{url: url, expiresAt: now.Add(ttl)}
}

// evictLocked makes room: first drops expired entries, then one arbitrary entry.
func (c *Cache) evictLocked(now time.Time) {
	for k, e := range c.items {
		if now.After(e.expiresAt) {
			delete(c.items, k)
		}
	}
	if len(c.items) < c.maxEntries {
		return
	}
	for k := range c.items {
		delete(c.items, k)
		return
	}
}
