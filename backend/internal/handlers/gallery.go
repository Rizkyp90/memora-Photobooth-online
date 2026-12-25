package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/apperr"
	"memora/backend/internal/httpx"
	"memora/backend/internal/models"
	"memora/backend/internal/services"
)

const maxGallerySessions = 100

// ListSessions is the visitor's gallery. There are no accounts: the list is
// exactly the sessions whose secret cookie this browser sends.
func (h *Handlers) ListSessions(c *gin.Context) {
	items := []models.GalleryItem{}
	seen, dropped := 0, 0
	for _, ck := range c.Request.Cookies() {
		id, found := strings.CutPrefix(ck.Name, sessionCookiePrefix)
		if !found || !sessionIDPattern.MatchString(id) {
			continue
		}
		if seen++; seen > maxGallerySessions {
			break
		}
		sess, err := h.Sessions.Authorize(c.Request.Context(), id, ck.Value)
		if errors.Is(err, apperr.ErrNotFound) {
			// Deleted or expired: drop the cookie so they do not pile up. Only a few per
			// request, so the response headers stay small enough for proxies.
			if dropped++; dropped <= 10 {
				c.SetSameSite(http.SameSiteStrictMode)
				c.SetCookie(ck.Name, "", -1, "/api", "", h.SecureCookies, true)
			}
			continue
		}
		if err != nil {
			httpx.FromError(c, err)
			return
		}
		item, ok, err := h.Gallery.Item(c.Request.Context(), sess)
		if err != nil {
			httpx.FromError(c, err)
			return
		}
		if ok {
			items = append(items, item)
		}
	}
	services.SortNewestFirst(items)
	httpx.OK(c, items)
}
