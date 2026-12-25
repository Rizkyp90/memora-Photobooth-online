// Package handlers translates HTTP requests into service and repository calls.
package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/httpx"
	"memora/backend/internal/middleware"
	"memora/backend/internal/repositories"
	"memora/backend/internal/services"
)

type Handlers struct {
	Auth          *services.AdminAuth
	Settings      *services.SettingsService
	Catalog       *repositories.CatalogRepository
	Content       *services.ContentService
	Assets        *services.AssetService
	Sessions      *services.SessionService
	Compositions  *services.CompositionService
	Shares        *services.ShareService
	Rooms         *services.RoomService
	Gallery       *services.GalleryService
	Guestbooks    *services.GuestbookService
	Moderation    *repositories.GuestbookRepository
	Admin         *services.AdminService
	Cleanup       *services.CleanupService
	MaxUpload     int64
	SecureCookies bool
}

func (h *Handlers) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := h.Catalog.Ping(ctx); err != nil {
		slog.Error("health check failed", "error", err)
		httpx.Fail(c, http.StatusServiceUnavailable, "database_unavailable", "The database is not reachable.")
		return
	}
	httpx.OK(c, gin.H{"status": "ok"})
}

func (h *Handlers) PublicSettings(c *gin.Context) {
	s, err := h.Settings.Public(c.Request.Context())
	if err != nil {
		slog.Error("load settings", "error", err)
		httpx.Internal(c)
		return
	}
	httpx.OK(c, s)
}

func (h *Handlers) Categories(c *gin.Context) {
	list, err := h.Content.ListCategories(c.Request.Context(), c.DefaultQuery("kind", "template"), true)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	httpx.OK(c, list)
}

type loginRequest struct {
	Username string `json:"username" binding:"required,max=64"`
	Password string `json:"password" binding:"required,max=128"`
}

func (h *Handlers) AdminLogin(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "Enter a username and a password.")
		return
	}
	if !h.Auth.Verify(req.Username, req.Password) {
		httpx.Fail(c, http.StatusUnauthorized, "invalid_credentials", "The username or password is not correct.")
		return
	}
	token, sess, err := h.Auth.Issue()
	if err != nil {
		slog.Error("issue admin session", "error", err)
		httpx.Internal(c)
		return
	}
	h.setCookie(c, token, int(h.Auth.TTL().Seconds()))
	httpx.OK(c, gin.H{"username": h.Auth.Username(), "csrfToken": h.Auth.CSRFToken(sess), "expiresAt": sess.Expires})
}

func (h *Handlers) AdminLogout(c *gin.Context) {
	h.Auth.Revoke(middleware.AdminSessionFrom(c))
	h.setCookie(c, "", -1)
	httpx.OK(c, gin.H{"loggedOut": true})
}

func (h *Handlers) AdminMe(c *gin.Context) {
	sess := middleware.AdminSessionFrom(c)
	httpx.OK(c, gin.H{"username": h.Auth.Username(), "csrfToken": h.Auth.CSRFToken(sess), "expiresAt": sess.Expires})
}

func (h *Handlers) AdminOverview(c *gin.Context) {
	ctx := c.Request.Context()
	o, err := h.Catalog.Overview(ctx)
	if err != nil {
		slog.Error("load overview", "error", err)
		httpx.Internal(c)
		return
	}
	if o.RecentSessions, err = h.Admin.Sessions(ctx, "all", 5); err != nil {
		slog.Error("load recent sessions", "error", err)
		httpx.Internal(c)
		return
	}
	if o.PopularTemplates, err = h.Admin.PopularTemplates(ctx, 5); err != nil {
		slog.Error("load popular templates", "error", err)
		httpx.Internal(c)
		return
	}
	o.MaintenanceMode = h.Settings.MaintenanceEnabled(ctx)
	lastRun, _, err := h.Settings.LastCleanup(ctx)
	if err != nil {
		slog.Warn("cleanup state not readable", "error", err)
	}
	o.CleanupLastRun = lastRun
	httpx.OK(c, o)
}

func (h *Handlers) setCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(services.AdminCookieName, value, maxAge, "/", "", h.SecureCookies, true)
}
