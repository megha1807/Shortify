package cache

import (
	"context"
	"testing"
	"time"
)

func TestCacheGetSetAndExpiry(t *testing.T) {
	ctx := context.Background()
	c := New(10)

	if _, ok := c.Get(ctx, "missing"); ok {
		t.Fatal("expected cache miss for unknown key")
	}

	c.Set(ctx, "abc", "https://example.com", time.Minute)
	got, ok := c.Get(ctx, "abc")
	if !ok || got != "https://example.com" {
		t.Fatalf("Get(abc) = (%q, %v), want (%q, true)", got, ok, "https://example.com")
	}

	c.Set(ctx, "shortlived", "https://example.org", 20*time.Millisecond)
	time.Sleep(40 * time.Millisecond)
	if _, ok := c.Get(ctx, "shortlived"); ok {
		t.Fatal("expected expired entry to miss")
	}
}

func TestCacheMaxEntries(t *testing.T) {
	ctx := context.Background()
	c := New(2)

	c.Set(ctx, "a", "https://a.example", time.Minute)
	c.Set(ctx, "b", "https://b.example", time.Minute)
	c.Set(ctx, "c", "https://c.example", time.Minute)

	c.mu.RLock()
	size := len(c.items)
	c.mu.RUnlock()

	if size > 2 {
		t.Fatalf("cache size = %d, want <= 2", size)
	}
}
