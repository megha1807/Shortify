package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	limiter := NewLimiter()
	router := gin.New()
	router.GET("/ping", limiter.Limit("test", 2, time.Minute), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	doReq := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	r1 := doReq()
	if r1.Code != http.StatusOK || r1.Header().Get("X-RateLimit-Remaining") != "1" {
		t.Fatalf("1st request: status=%d remaining=%q", r1.Code, r1.Header().Get("X-RateLimit-Remaining"))
	}

	r2 := doReq()
	if r2.Code != http.StatusOK || r2.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("2nd request: status=%d remaining=%q", r2.Code, r2.Header().Get("X-RateLimit-Remaining"))
	}

	r3 := doReq()
	if r3.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd request: status=%d, want 429", r3.Code)
	}
	if r3.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}
}
