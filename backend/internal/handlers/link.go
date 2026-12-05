package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"shortify/backend/internal/services"
	"shortify/backend/internal/shortcode"
)

type LinkHandler struct {
	links *services.LinkService
}

func NewLinkHandler(links *services.LinkService) *LinkHandler {
	return &LinkHandler{links: links}
}

type createLinkRequest struct {
	URL            string `json:"url" binding:"required,max=2048"`
	Alias          string `json:"alias" binding:"max=32"`
	ExpiresInHours int    `json:"expires_in_hours"`
}

func (h *LinkHandler) Create(c *gin.Context) {
	var req createLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}
	link, err := h.links.Create(c.Request.Context(), req.URL, req.Alias, req.ExpiresInHours)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, link)
}

func (h *LinkHandler) Get(c *gin.Context) {
	code := c.Param("code")
	if !shortcode.Valid(code) {
		c.JSON(http.StatusNotFound, gin.H{"error": "link not found"})
		return
	}
	link, err := h.links.Get(c.Request.Context(), code)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, link)
}

func (h *LinkHandler) Analytics(c *gin.Context) {
	code := c.Param("code")
	if !shortcode.Valid(code) {
		c.JSON(http.StatusNotFound, gin.H{"error": "link not found"})
		return
	}
	days := 7
	if v, err := strconv.Atoi(c.Query("days")); err == nil {
		days = v
	}
	if days < 1 {
		days = 1
	}
	if days > 90 {
		days = 90
	}
	data, err := h.links.Analytics(c.Request.Context(), code, days)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, data)
}
