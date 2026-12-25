package handlers

import (
	"io"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/httpx"
	"memora/backend/internal/models"
	"memora/backend/internal/services"
)

var shareIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

func (h *Handlers) UploadExport(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	data, ok := h.readUpload(c)
	if !ok {
		return
	}
	respond(c, gin.H{"saved": true}, h.Shares.SaveExport(c.Request.Context(), sess, data))
}

func streamImage(c *gin.Context, rc io.ReadCloser, mime, cache string, download bool) {
	defer rc.Close()
	c.Header("Content-Type", mime)
	c.Header("Cache-Control", cache)
	if download {
		ext := ".jpg"
		if mime == "image/png" {
			ext = ".png"
		}
		c.Header("Content-Disposition", `attachment; filename="memora-result`+ext+`"`)
	}
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func (h *Handlers) OwnerExport(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	rc, mime, err := h.Shares.OwnerExport(c.Request.Context(), sess, c.DefaultQuery("variant", "preview"))
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	streamImage(c, rc, mime, "private, no-cache", c.Query("download") == "1")
}

func (h *Handlers) CreateShare(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	var in models.ShareInput
	if !bindJSON(c, &in) {
		return
	}
	share, token, err := h.Shares.Create(c.Request.Context(), sess, in)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	// Sharing keeps the session longer, so the owner's cookie must live as long.
	h.refreshSessionCookie(c, sess.ID)
	// The token is returned only here. The server keeps just its hash.
	httpx.OK(c, gin.H{"share": share, "token": token})
}

func (h *Handlers) ListShares(c *gin.Context) {
	if sess, ok := h.session(c); ok {
		list, err := h.Shares.List(c.Request.Context(), sess)
		respond(c, list, err)
	}
}

func (h *Handlers) UpdateShare(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok || !validShareID(c) {
		return
	}
	var in models.ShareInput
	if !bindJSON(c, &in) {
		return
	}
	share, err := h.Shares.Update(c.Request.Context(), sess, c.Param("shareId"), in)
	respond(c, share, err)
}

func (h *Handlers) RevokeShare(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok || !validShareID(c) {
		return
	}
	respond(c, gin.H{"revoked": true}, h.Shares.Revoke(c.Request.Context(), sess, c.Param("shareId")))
}

func validShareID(c *gin.Context) bool {
	if !shareIDPattern.MatchString(c.Param("shareId")) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That link was not found.")
		return false
	}
	return true
}

// isOwner says whether this browser holds the cookie of the given session.
func (h *Handlers) isOwner(c *gin.Context) func(string) bool {
	return func(sessionID string) bool {
		token, err := c.Cookie(sessionCookiePrefix + sessionID)
		if err != nil {
			return false
		}
		_, err = h.Sessions.Authorize(c.Request.Context(), sessionID, token)
		return err == nil
	}
}

func (h *Handlers) PublicShare(c *gin.Context) {
	token := c.Param("token")
	rec, err := h.Shares.Resolve(c.Request.Context(), token, h.isOwner(c))
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	httpx.OK(c, services.PublicShareOf(token, rec))
}

func (h *Handlers) PublicShareImage(c *gin.Context) {
	rec, err := h.Shares.Resolve(c.Request.Context(), c.Param("token"), h.isOwner(c))
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	variant := c.DefaultQuery("variant", "preview")
	rc, mime, err := h.Shares.OpenShared(c.Request.Context(), rec, variant)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	cache := "public, max-age=300"
	if rec.Visibility == "private" {
		cache = "private, no-cache"
	}
	streamImage(c, rc, mime, cache, c.Query("download") == "1")
}
