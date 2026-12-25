package handlers

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/httpx"
)

func idParam(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		httpx.Fail(c, http.StatusBadRequest, "invalid_id", "That item id is not valid.")
		return 0, false
	}
	return id, true
}

func bindJSON(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "The request could not be read. Check the fields and try again.")
		return false
	}
	return true
}

// respond writes data on success or the mapped error.
func respond(c *gin.Context, data any, err error) {
	if err != nil {
		httpx.FromError(c, err)
		return
	}
	httpx.OK(c, data)
}

func formUint(c *gin.Context, key string) *uint64 {
	v := strings.TrimSpace(c.PostForm(key))
	if v == "" {
		return nil
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

func formBool(c *gin.Context, key string) *bool {
	v := strings.TrimSpace(c.PostForm(key))
	if v == "" {
		return nil
	}
	b := v == "true" || v == "1" || v == "on"
	return &b
}

func formTags(c *gin.Context) []string {
	var tags []string
	for _, t := range strings.Split(c.PostForm("tags"), ",") {
		tags = append(tags, t)
	}
	return tags
}

// readUpload reads the "file" part of a multipart request, enforcing the size limit.
func (h *Handlers) readUpload(c *gin.Context) ([]byte, bool) {
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Fail(c, http.StatusBadRequest, "file_required", "Choose a file to upload. It may also be larger than the upload limit.")
		return nil, false
	}
	if fh.Size > h.MaxUpload {
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "That file is larger than the upload limit.")
		return nil, false
	}
	f, err := fh.Open()
	if err != nil {
		httpx.Internal(c)
		return nil, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, h.MaxUpload+1))
	if err != nil || int64(len(data)) > h.MaxUpload {
		httpx.Fail(c, http.StatusBadRequest, "file_unreadable", "The file could not be read.")
		return nil, false
	}
	return data, true
}
