package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/httpx"
	"memora/backend/internal/models"
)

func entryParam(c *gin.Context, name string) (string, bool) {
	id := c.Param(name)
	if !shareIDPattern.MatchString(id) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That message was not found.")
		return "", false
	}
	return id, true
}

func (h *Handlers) Guestbook(c *gin.Context) {
	view, err := h.Guestbooks.View(c.Request.Context(), c.Param("token"), h.isOwner(c))
	respond(c, view, err)
}

func (h *Handlers) PostGuestbook(c *gin.Context) {
	var in models.GuestbookPost
	if !bindJSON(c, &in) {
		return
	}
	entry, err := h.Guestbooks.Post(c.Request.Context(), c.Param("token"), in, h.isOwner(c))
	respond(c, entry, err)
}

func (h *Handlers) ReactGuestbook(c *gin.Context) {
	id, ok := entryParam(c, "messageId")
	if !ok {
		return
	}
	var in struct {
		Emoji string `json:"emoji"`
	}
	if !bindJSON(c, &in) {
		return
	}
	respond(c, gin.H{"added": true}, h.Guestbooks.React(c.Request.Context(), c.Param("token"), id, in.Emoji, h.isOwner(c)))
}

func (h *Handlers) ReportGuestbook(c *gin.Context) {
	if id, ok := entryParam(c, "messageId"); ok {
		respond(c, gin.H{"reported": true}, h.Guestbooks.Report(c.Request.Context(), c.Param("token"), id, h.isOwner(c)))
	}
}

func (h *Handlers) DeleteGuestbookMessage(c *gin.Context) {
	if id, ok := entryParam(c, "messageId"); ok {
		respond(c, gin.H{"deleted": true}, h.Guestbooks.DeleteByToken(c.Request.Context(), c.Param("token"), id, h.isOwner(c)))
	}
}

func (h *Handlers) OwnerGuestbook(c *gin.Context) {
	if sess, ok := h.session(c); ok {
		list, err := h.Guestbooks.OwnerList(c.Request.Context(), sess)
		respond(c, list, err)
	}
}

func (h *Handlers) OwnerDeleteMessage(c *gin.Context) {
	sess, ok := h.session(c)
	if !ok {
		return
	}
	if id, ok := entryParam(c, "messageId"); ok {
		respond(c, gin.H{"deleted": true}, h.Guestbooks.OwnerDelete(c.Request.Context(), sess, id))
	}
}

// ---- admin moderation

func (h *Handlers) AdminGuestbook(c *gin.Context) {
	list, err := h.Moderation.AdminList(c.Request.Context(), c.DefaultQuery("filter", "all"))
	respond(c, list, err)
}

// moderate runs an admin action and records it in the audit log.
func (h *Handlers) moderate(c *gin.Context, action, id string, err error) {
	if err == nil {
		h.Content.Record(c.Request.Context(), action, id)
	}
	respond(c, gin.H{"saved": true}, err)
}

func (h *Handlers) AdminHideMessage(c *gin.Context) {
	id, ok := entryParam(c, "messageId")
	if !ok {
		return
	}
	var in struct {
		Hidden *bool `json:"hidden" binding:"required"`
	}
	if !bindJSON(c, &in) {
		return
	}
	action := "guestbook.restore"
	if *in.Hidden {
		action = "guestbook.hide"
	}
	h.moderate(c, action, id, h.Moderation.SetHidden(c.Request.Context(), id, *in.Hidden))
}

func (h *Handlers) AdminDeleteMessage(c *gin.Context) {
	if id, ok := entryParam(c, "messageId"); ok {
		h.moderate(c, "guestbook.delete", id, h.Moderation.AdminDelete(c.Request.Context(), id))
	}
}

func (h *Handlers) AdminBlockGuestbook(c *gin.Context) {
	id, ok := entryParam(c, "shareId")
	if !ok {
		return
	}
	var in struct {
		Blocked *bool `json:"blocked" binding:"required"`
	}
	if !bindJSON(c, &in) {
		return
	}
	action := "guestbook.unblock"
	if *in.Blocked {
		action = "guestbook.block"
	}
	h.moderate(c, action, id, h.Moderation.SetBlocked(c.Request.Context(), id, *in.Blocked))
}
