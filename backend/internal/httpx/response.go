// Package httpx gives every endpoint the same JSON envelope.
package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/apperr"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type envelope struct {
	Data  any       `json:"data,omitempty"`
	Error *APIError `json:"error,omitempty"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, envelope{Data: data})
}

func Fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, envelope{Error: &APIError{Code: code, Message: message}})
}

func Internal(c *gin.Context) {
	Fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong on our side. Please try again.")
}

// FromError turns a service error into the matching response.
func FromError(c *gin.Context, err error) {
	var inv apperr.Invalid
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		Fail(c, http.StatusNotFound, "not_found", "That item was not found.")
	case errors.Is(err, apperr.ErrConflict):
		Fail(c, http.StatusConflict, "conflict", "An item with that name already exists.")
	case errors.Is(err, apperr.ErrInUse):
		Fail(c, http.StatusConflict, "in_use", "This item is still used elsewhere. Remove it there first.")
	case errors.Is(err, apperr.ErrGone):
		Fail(c, http.StatusGone, "gone", "This link has expired or was turned off by its owner.")
	case errors.Is(err, apperr.ErrForbidden):
		Fail(c, http.StatusForbidden, "forbidden", "Only the host can do that.")
	case errors.Is(err, apperr.ErrPrivate):
		Fail(c, http.StatusForbidden, "private", "The owner has made this link private.")
	case errors.As(err, &inv):
		Fail(c, http.StatusBadRequest, "invalid_request", inv.Error())
	default:
		slog.Error("request failed", "error", err)
		Internal(c)
	}
}
