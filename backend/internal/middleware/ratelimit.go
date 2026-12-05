package middleware

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type window struct {
	count   int
	resetAt time.Time
}

// Limiter is an in-memory fixed-window rate limiter keyed by name + client IP.
type Limiter struct {
	mu      sync.Mutex
	windows map[string]*window
}

func NewLimiter() *Limiter {
	return &Limiter{windows: make(map[string]*window)}
}

func (l *Limiter) allow(key string, limit int, win time.Duration) (ok bool, remaining int, retryAfter time.Duration) {
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	w, found := l.windows[key]
	if !found || now.After(w.resetAt) {
		w = &window{resetAt: now.Add(win)}
		l.windows[key] = w
	}
	w.count++

	if w.count > limit {
		return false, 0, w.resetAt.Sub(now)
	}
	return true, limit - w.count, 0
}

// Cleanup removes expired windows on a timer so memory doesn't grow forever.
// Run it in a goroutine; it stops when ctx is cancelled.
func (l *Limiter) Cleanup(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			l.mu.Lock()
			for k, w := range l.windows {
				if now.After(w.resetAt) {
					delete(l.windows, k)
				}
			}
			l.mu.Unlock()
		}
	}
}

// Limit returns middleware allowing `limit` requests per `win` per client IP.
func (l *Limiter) Limit(name string, limit int, win time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, remaining, retry := l.allow(name+":"+c.ClientIP(), limit, win)

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))

		if !ok {
			secs := int(math.Ceil(retry.Seconds()))
			if secs < 1 {
				secs = 1
			}
			c.Header("Retry-After", strconv.Itoa(secs))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests, slow down"})
			return
		}
		c.Next()
	}
}
