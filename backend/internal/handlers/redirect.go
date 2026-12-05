package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"shortify/backend/internal/analytics"
	"shortify/backend/internal/services"
	"shortify/backend/internal/shortcode"
)

type RedirectHandler struct {
	links    *services.LinkService
	recorder *analytics.Recorder
}

func NewRedirectHandler(links *services.LinkService, rec *analytics.Recorder) *RedirectHandler {
	return &RedirectHandler{links: links, recorder: rec}
}

func (h *RedirectHandler) Redirect(c *gin.Context) {
	code := c.Param("code")
	if !shortcode.Valid(code) {
		c.JSON(http.StatusNotFound, gin.H{"error": "link not found"})
		return
	}

	dest, hit, err := h.links.Resolve(c.Request.Context(), code)
	if err != nil {
		respondError(c, err)
		return
	}

	h.recorder.Record(analytics.ClickEvent{
		Code:      code,
		Referrer:  c.Request.Referer(),
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
		At:        time.Now().UTC(),
	})

	if hit {
		c.Header("X-Cache", "HIT")
	} else {
		c.Header("X-Cache", "MISS")
	}
	// 302 (not 301) so browsers don't cache the redirect and every click is counted.
	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, dest)
}
