package handlers

import (
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/apperr"
	"memora/backend/internal/httpx"
	"memora/backend/internal/services"
)

var roomCodePattern = regexp.MustCompile(`^[A-HJ-NP-Z2-9]{8}$`)

const roomCookiePrefix = "mp_"

// roomFail turns room errors into responses. A room that is over is "gone", not "missing".
func roomFail(c *gin.Context, err error) {
	if err == apperr.ErrGone {
		httpx.Fail(c, http.StatusGone, "room_ended", "This room has closed or expired.")
		return
	}
	httpx.FromError(c, err)
}

func respondRoom(c *gin.Context, data any, err error) {
	if err != nil {
		roomFail(c, err)
		return
	}
	httpx.OK(c, data)
}

func roomCode(c *gin.Context) (string, bool) {
	code := strings.ToUpper(strings.TrimSpace(c.Param("code")))
	if !roomCodePattern.MatchString(code) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That room code is not valid.")
		return "", false
	}
	return code, true
}

// roomAuth identifies the caller from their room cookie.
func (h *Handlers) roomAuth(c *gin.Context) (code, pid string, ok bool) {
	code, ok = roomCode(c)
	if !ok {
		return
	}
	cookie, _ := c.Cookie(roomCookiePrefix + code)
	pid, err := h.Rooms.Authenticate(code, cookie)
	if err != nil {
		if err == apperr.ErrGone {
			roomFail(c, err)
		} else {
			httpx.Fail(c, http.StatusNotFound, "not_in_room", "You are not in this room, or you were removed.")
		}
		return "", "", false
	}
	return code, pid, true
}

func (h *Handlers) setRoomCookie(c *gin.Context, code, value string, maxAge int) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(roomCookiePrefix+code, value, maxAge, "/api", "", h.SecureCookies, true)
}

func (h *Handlers) startedRoom(c *gin.Context, j services.RoomJoin) {
	h.setRoomCookie(c, j.Code, j.ParticipantID+"."+j.Token, 24*3600)
	if j.SessionID != "" {
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie(sessionCookiePrefix+j.SessionID, j.SessionToken, 24*3600, "/api", "", h.SecureCookies, true)
	}
	httpx.OK(c, j.Snapshot)
}

func (h *Handlers) CreateRoom(c *gin.Context) {
	var in services.CreateRoomInput
	if !bindJSON(c, &in) {
		return
	}
	settings, err := h.Settings.Public(c.Request.Context())
	if err != nil {
		httpx.Internal(c)
		return
	}
	if in.Capacity > settings.MaxRoomCapacity {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "This site allows rooms of up to "+strconv.Itoa(settings.MaxRoomCapacity)+" people.")
		return
	}
	j, err := h.Rooms.Create(c.Request.Context(), in)
	if err != nil {
		roomFail(c, err)
		return
	}
	h.startedRoom(c, j)
}

type joinRequest struct {
	Code string `json:"code"`
	Name string `json:"displayName"`
}

func (h *Handlers) JoinRoom(c *gin.Context) {
	var in joinRequest
	if !bindJSON(c, &in) {
		return
	}
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if !roomCodePattern.MatchString(code) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That room code is not valid.")
		return
	}
	j, err := h.Rooms.Join(code, in.Name)
	if err != nil {
		roomFail(c, err)
		return
	}
	h.startedRoom(c, j)
}

func (h *Handlers) RoomPreview(c *gin.Context) {
	code, ok := roomCode(c)
	if !ok {
		return
	}
	p, err := h.Rooms.Preview(code)
	respondRoom(c, p, err)
}

func (h *Handlers) GetRoom(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	if !ok {
		return
	}
	snap, err := h.Rooms.Snapshot(code, pid)
	respondRoom(c, snap, err)
}

// snapshotAfter answers a change with the room as the caller now sees it.
func (h *Handlers) snapshotAfter(c *gin.Context, code, pid string, err error) {
	if err != nil {
		roomFail(c, err)
		return
	}
	snap, err := h.Rooms.Snapshot(code, pid)
	respondRoom(c, snap, err)
}

func (h *Handlers) RoomReady(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	var in struct {
		Ready bool `json:"ready"`
	}
	if !ok || !bindJSON(c, &in) {
		return
	}
	h.snapshotAfter(c, code, pid, h.Rooms.SetReady(code, pid, in.Ready))
}

func (h *Handlers) RoomConfig(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	var in struct {
		PhotosPerPerson  int `json:"photosPerPerson"`
		CountdownSeconds int `json:"countdownSeconds"`
	}
	if !ok || !bindJSON(c, &in) {
		return
	}
	h.snapshotAfter(c, code, pid, h.Rooms.SetConfig(code, pid, in.PhotosPerPerson, in.CountdownSeconds))
}

func (h *Handlers) RoomLock(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	var in struct {
		Locked bool `json:"locked"`
	}
	if !ok || !bindJSON(c, &in) {
		return
	}
	h.snapshotAfter(c, code, pid, h.Rooms.SetLocked(code, pid, in.Locked))
}

func (h *Handlers) RoomKick(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	var in struct {
		ParticipantID string `json:"participantId"`
	}
	if !ok || !bindJSON(c, &in) {
		return
	}
	h.snapshotAfter(c, code, pid, h.Rooms.Kick(c.Request.Context(), code, pid, in.ParticipantID))
}

func (h *Handlers) RoomStart(c *gin.Context) {
	if code, pid, ok := h.roomAuth(c); ok {
		h.snapshotAfter(c, code, pid, h.Rooms.Start(code, pid))
	}
}

func (h *Handlers) RoomSubmit(c *gin.Context) {
	if code, pid, ok := h.roomAuth(c); ok {
		h.snapshotAfter(c, code, pid, h.Rooms.Submit(code, pid))
	}
}

func (h *Handlers) RoomLeave(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	if !ok {
		return
	}
	if err := h.Rooms.Leave(c.Request.Context(), code, pid); err != nil {
		roomFail(c, err)
		return
	}
	h.setRoomCookie(c, code, "", -1)
	httpx.OK(c, gin.H{"left": true})
}

func (h *Handlers) RoomClose(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	if !ok {
		return
	}
	if err := h.Rooms.Close(code, pid); err != nil {
		roomFail(c, err)
		return
	}
	httpx.OK(c, gin.H{"closed": true})
}

func (h *Handlers) RoomCompose(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	if !ok {
		return
	}
	sid, err := h.Rooms.Compose(c.Request.Context(), code, pid)
	respondRoom(c, gin.H{"sessionId": sid}, err)
}

func (h *Handlers) RoomComplete(c *gin.Context) {
	if code, pid, ok := h.roomAuth(c); ok {
		h.snapshotAfter(c, code, pid, h.Rooms.Complete(c.Request.Context(), code, pid))
	}
}

func (h *Handlers) RoomUploadPhoto(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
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
	p, err := h.Rooms.AddPhoto(c.Request.Context(), code, pid, slot, data)
	respondRoom(c, p, err)
}

func (h *Handlers) RoomMyPhotos(c *gin.Context) {
	if code, pid, ok := h.roomAuth(c); ok {
		list, err := h.Rooms.MyPhotos(c.Request.Context(), code, pid)
		respondRoom(c, list, err)
	}
}

func (h *Handlers) RoomPhotoFile(c *gin.Context) {
	code, pid, ok := h.roomAuth(c)
	if !ok {
		return
	}
	if !sessionIDPattern.MatchString(c.Param("photoId")) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "That photo was not found.")
		return
	}
	variant := c.DefaultQuery("variant", "preview")
	rc, err := h.Rooms.OpenPhoto(c.Request.Context(), code, pid, c.Param("photoId"), variant)
	if err != nil {
		roomFail(c, err)
		return
	}
	defer rc.Close()
	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=3600")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func (h *Handlers) RoomResult(c *gin.Context) {
	code, _, ok := h.roomAuth(c)
	if !ok {
		return
	}
	rc, mime, err := h.Rooms.Result(c.Request.Context(), code, c.DefaultQuery("variant", "preview"))
	if err != nil {
		roomFail(c, err)
		return
	}
	streamImage(c, rc, mime, "private, no-cache", c.Query("download") == "1")
}
