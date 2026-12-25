package handlers

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/repositories"
)

func publicFilter(c *gin.Context) repositories.ListFilter {
	return repositories.ListFilter{ActiveOnly: true, Category: c.Query("category"), Query: strings.TrimSpace(c.Query("q"))}
}

func (h *Handlers) PublicBackdrops(c *gin.Context) {
	list, err := h.Content.ListBackdrops(c.Request.Context(), publicFilter(c))
	respond(c, list, err)
}

func (h *Handlers) PublicStickers(c *gin.Context) {
	list, err := h.Content.ListStickers(c.Request.Context(), publicFilter(c))
	respond(c, list, err)
}

func (h *Handlers) PublicFonts(c *gin.Context) {
	list, err := h.Content.ListFonts(c.Request.Context(), true)
	respond(c, list, err)
}

func (h *Handlers) PublicFilters(c *gin.Context) {
	list, err := h.Content.ListFilters(c.Request.Context(), true)
	respond(c, list, err)
}

func (h *Handlers) PublicFrames(c *gin.Context) {
	list, err := h.Content.ListFrames(c.Request.Context(), true)
	respond(c, list, err)
}

func (h *Handlers) PublicTemplates(c *gin.Context) {
	list, err := h.Content.ListTemplates(c.Request.Context(), true, c.Query("category"))
	respond(c, list, err)
}

func (h *Handlers) PublicTemplate(c *gin.Context) {
	t, err := h.Content.TemplateBySlug(c.Request.Context(), c.Param("slug"), true)
	respond(c, t, err)
}

// AssetFile streams an admin managed file. The browser only ever sees the id.
func (h *Handlers) AssetFile(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	a, rc, err := h.Assets.Open(c.Request.Context(), id)
	if err != nil {
		respond(c, nil, err)
		return
	}
	defer rc.Close()
	c.Header("Content-Type", a.MimeType)
	c.Header("Content-Length", strconv.FormatUint(a.SizeBytes, 10))
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}
