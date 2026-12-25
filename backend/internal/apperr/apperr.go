// Package apperr defines errors that map to HTTP responses.
package apperr

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
	ErrInUse     = errors.New("in use")
	ErrGone      = errors.New("gone")
	ErrPrivate   = errors.New("private")
	ErrForbidden = errors.New("forbidden")
)

// Invalid carries a message that is safe to show to the admin.
type Invalid string

func (e Invalid) Error() string { return string(e) }
