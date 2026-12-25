package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/apperr"
	"memora/backend/internal/httpx"
	"memora/backend/internal/models"
)

// AdminRooms lists rooms that still have live state plus the most recent rows.
func (h *Handlers) AdminRooms(c *gin.Context) {
	live := h.Rooms.Manager().AdminList()
	recent, err := h.Admin.RoomHistory(c.Request.Context(), 60)
	if err != nil {
		slog.Error("load room history", "error", err)
		httpx.Internal(c)
		return
	}
	liveCodes := map[string]bool{}
	for _, r := range live {
		liveCodes[r.Code] = true
	}
	for i := range recent {
		recent[i].Live = liveCodes[recent[i].Code]
	}
	httpx.OK(c, gin.H{"live": live, "recent": recent})
}

// AdminCloseRoom ends a problematic room. Live rooms are ended in memory and
// told over the socket; rooms that already ended only get their row updated.
func (h *Handlers) AdminCloseRoom(c *gin.Context) {
	code := strings.ToUpper(strings.TrimSpace(c.Param("code")))
	if !roomCodePattern.MatchString(code) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That room code is not valid.")
		return
	}
	liveErr := h.Rooms.Manager().AdminClose(code)
	if liveErr != nil && !errors.Is(liveErr, apperr.ErrNotFound) {
		httpx.FromError(c, liveErr)
		return
	}
	closedRecord, err := h.Admin.CloseRoomRecord(c.Request.Context(), code)
	if err != nil {
		slog.Error("close room record", "error", err)
		httpx.Internal(c)
		return
	}
	if errors.Is(liveErr, apperr.ErrNotFound) && !closedRecord {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That room is not active and was not found.")
		return
	}
	h.Content.Record(c.Request.Context(), "room.close", code)
	httpx.OK(c, gin.H{"closed": true, "code": code})
}

// AdminGallery lists stored sessions with the current disk usage.
func (h *Handlers) AdminGallery(c *gin.Context) {
	items, err := h.Admin.Sessions(c.Request.Context(), c.DefaultQuery("filter", "all"), 100)
	if err != nil {
		slog.Error("load admin gallery", "error", err)
		httpx.Internal(c)
		return
	}
	httpx.OK(c, gin.H{"sessions": items, "storage": h.Admin.Usage(c.Request.Context())})
}

// AdminDeleteSession removes one session, its photos and its finished images.
func (h *Handlers) AdminDeleteSession(c *gin.Context) {
	id := c.Param("id")
	if !sessionIDPattern.MatchString(id) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That session was not found.")
		return
	}
	if err := h.Admin.DeleteSession(c.Request.Context(), id); err != nil {
		httpx.FromError(c, err)
		return
	}
	h.Content.Record(c.Request.Context(), "gallery.delete", id)
	httpx.OK(c, gin.H{"deleted": true})
}

func (h *Handlers) AdminSettings(c *gin.Context) {
	s, err := h.Settings.Admin(c.Request.Context())
	respond(c, s, err)
}

func (h *Handlers) AdminUpdateSettings(c *gin.Context) {
	var in models.AdminSettingsInput
	if !bindJSON(c, &in) {
		return
	}
	s, err := h.Settings.Update(c.Request.Context(), in)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	h.Content.Record(c.Request.Context(), "settings.update", "system")
	respond(c, s, err)
}

func (h *Handlers) AdminCleanupStatus(c *gin.Context) {
	status, err := h.Cleanup.Status(c.Request.Context())
	respond(c, status, err)
}

// AdminRunCleanup runs one retention pass now and returns what it removed.
func (h *Handlers) AdminRunCleanup(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 2*time.Minute)
	defer cancel()
	report, err := h.Cleanup.Run(ctx)
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	h.Content.Record(c.Request.Context(), "cleanup.run", "system")
	httpx.OK(c, report)
}

// AdminStorage returns only the disk numbers, for the gallery page refresh.
func (h *Handlers) AdminStorage(c *gin.Context) {
	httpx.OK(c, h.Admin.Usage(c.Request.Context()))
}
