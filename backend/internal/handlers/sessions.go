package handlers

import (
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/httpx"
	"memora/backend/internal/models"
)

var sessionIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

const sessionCookiePrefix = "ms_"

// session loads the session named in the URL after checking its cookie.
func (h *Handlers) session(c *gin.Context) (models.PhotoSession, bool) {
	id := c.Param("id")
	if !sessionIDPattern.MatchString(id) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "This session was not found. It may have expired.")
		return models.PhotoSession{}, false
	}
	token, _ := c.Cookie(sessionCookiePrefix + id)
	sess, err := h.Sessions.Authorize(c.Request.Context(), id, token)
	if err != nil {
		httpx.Fail(c, http.StatusNotFound, "not_found", "This session was not found. It may have expired.")
		return sess, false
	}
	return sess, true
}

func (h *Handlers) CreateSession(c *gin.Context) {
	var in models.SessionInput
	if !bindJSON(c, &in) {
		return
	}
	sess, token, err := h.Sessions.Create(c.Request.Context(), in)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	h.setSessionCookie(c, sess, token)
	httpx.OK(c, sess)
}

func (h *Handlers) setSessionCookie(c *gin.Context, sess models.PhotoSession, token string) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(sessionCookiePrefix+sess.ID, token, int(time.Until(sess.ExpiresAt).Seconds()), "/api", "", h.SecureCookies, true)
}

// refreshSessionCookie renews the cookie after the session's expiry may have moved.
func (h *Handlers) refreshSessionCookie(c *gin.Context, id string) {
	token, err := c.Cookie(sessionCookiePrefix + id)
	if err != nil {
		return
	}
	if sess, err := h.Sessions.Authorize(c.Request.Context(), id, token); err == nil {
		h.setSessionCookie(c, sess, token)
	}
}

func (h *Handlers) GetSession(c *gin.Context) {
	if sess, ok := h.session(c); ok {
		httpx.OK(c, sess)
	}
}

func (h *Handlers) UpdateSession(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	var in models.SessionSelection
	if !bindJSON(c, &in) {
		return
	}
	updated, err := h.Sessions.Select(c.Request.Context(), sess, in)
	respond(c, updated, err)
}

func (h *Handlers) DeleteSession(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	if err := h.Sessions.DeleteSession(c.Request.Context(), sess); err != nil {
		httpx.FromError(c, err)
		return
	}
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(sessionCookiePrefix+sess.ID, "", -1, "/api", "", h.SecureCookies, true)
	httpx.OK(c, gin.H{"deleted": true})
}

func (h *Handlers) UploadPhoto(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	slot, err := strconv.Atoi(c.PostForm("slot"))
	if err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "Say which photo slot this is for.")
		return
	}
	data, ok := h.readUpload(c)
	if !ok {
		return
	}
	p, err := h.Sessions.AddPhoto(c.Request.Context(), sess, slot, data)
	respond(c, p, err)
}

func (h *Handlers) DeletePhoto(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	if !sessionIDPattern.MatchString(c.Param("photoId")) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That photo was not found.")
		return
	}
	deleted(c, h.Sessions.DeletePhoto(c.Request.Context(), sess, c.Param("photoId")))
}

func (h *Handlers) PhotoFile(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	if !sessionIDPattern.MatchString(c.Param("photoId")) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That photo was not found.")
		return
	}
	variant := c.DefaultQuery("variant", "preview")
	if variant != "preview" && variant != "original" {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "Choose the preview or original version.")
		return
	}
	rc, err := h.Sessions.OpenPhoto(c.Request.Context(), sess, c.Param("photoId"), variant)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	defer rc.Close()
	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=3600")
	if variant == "original" {
		c.Header("Content-Disposition", `attachment; filename="memora-photo.jpg"`)
	}
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func (h *Handlers) GetComposition(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	comp, err := h.Compositions.Get(c.Request.Context(), sess)
	respond(c, comp, err)
}

func (h *Handlers) SaveComposition(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	var in models.CompositionInput
	if !bindJSON(c, &in) {
		return
	}
	version, err := h.Compositions.Save(c.Request.Context(), sess, in)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	httpx.OK(c, gin.H{"version": version})
}
