package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
	"memora/backend/internal/storage"
)

const maxSoloPhotos = 4

var allowedCountdowns = map[int]bool{3: true, 5: true, 10: true}

// SessionService runs anonymous photo sessions. A session is proven by a random
// token that only the creating browser holds. Only its hash is stored.
type SessionService struct {
	sessions  *repositories.SessionRepository
	comps     *repositories.CompositionRepository
	templates *repositories.TemplateRepository
	files     storage.Store
	settings  *SettingsService
}

func NewSessionService(s *repositories.SessionRepository, c *repositories.CompositionRepository, t *repositories.TemplateRepository, files storage.Store, settings *SettingsService) *SessionService {
	return &SessionService{sessions: s, comps: c, templates: t, files: files, settings: settings}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Create starts a session and returns it with the secret token (shown once).
func (s *SessionService) Create(ctx context.Context, in models.SessionInput) (models.PhotoSession, string, error) {
	if in.CountdownSeconds == 0 {
		in.CountdownSeconds = 3
	}
	if !allowedCountdowns[in.CountdownSeconds] {
		return models.PhotoSession{}, "", apperr.Invalid("Choose a countdown of 3, 5 or 10 seconds.")
	}
	sess := models.PhotoSession{ID: randHex(16), Kind: "solo", Mode: "strip", PhotoCount: in.PhotoCount, CountdownSeconds: in.CountdownSeconds, BackdropID: in.BackdropID, Status: "active"}

	if in.TemplateSlug != "" {
		t, err := s.templateFor(ctx, in.TemplateSlug)
		if err != nil {
			return sess, "", err
		}
		sess.TemplateID, sess.TemplateSlug, sess.Mode = &t.ID, &t.Slug, t.Mode
		sess.PhotoCount = len(t.Frame.Slots)
	}
	if sess.PhotoCount < 1 || sess.PhotoCount > maxSoloPhotos {
		return sess, "", apperr.Invalid("Choose between 1 and 4 photos.")
	}

	settings, err := s.settings.Public(ctx)
	if err != nil {
		return sess, "", err
	}
	sess.CreatedAt = time.Now().UTC()
	sess.ExpiresAt = sess.CreatedAt.Add(time.Duration(settings.PhotoRetentionHours) * time.Hour)
	token, err := newToken()
	if err != nil {
		return sess, "", err
	}
	if err := s.sessions.Create(ctx, sess, hashToken(token)); err != nil {
		return sess, "", err
	}
	sess.Photos = []models.Photo{}
	return sess, token, nil
}

func (s *SessionService) templateFor(ctx context.Context, slug string) (models.Template, error) {
	t, err := s.templates.GetBySlug(ctx, slug, true)
	if err != nil {
		return t, apperr.Invalid("That template is not available.")
	}
	if t.Frame == nil || len(t.Frame.Slots) < 1 || len(t.Frame.Slots) > maxSoloPhotos {
		return t, apperr.Invalid("That template needs more photos than the solo booth can take.")
	}
	return t, nil
}

// Authorize loads a live session and checks the token in constant time.
// A wrong token and a missing session look the same to the caller.
func (s *SessionService) Authorize(ctx context.Context, id, token string) (models.PhotoSession, error) {
	sess, hash, err := s.sessions.Get(ctx, id)
	if err != nil {
		return sess, err
	}
	if token == "" || subtle.ConstantTimeCompare([]byte(hash), []byte(hashToken(token))) != 1 {
		return models.PhotoSession{}, apperr.ErrNotFound
	}
	if sess.Photos, err = s.sessions.Photos(ctx, id); err != nil {
		return sess, err
	}
	return sess, nil
}

func (s *SessionService) Select(ctx context.Context, sess models.PhotoSession, in models.SessionSelection) (models.PhotoSession, error) {
	templateID, backdropID, mode := sess.TemplateID, sess.BackdropID, sess.Mode
	title := sess.Title
	if in.Title != nil {
		var err error
		if title, err = cleanLine("Title", *in.Title, 80); err != nil {
			return sess, err
		}
	}
	if in.TemplateSlug != nil {
		if *in.TemplateSlug == "" {
			templateID = nil
		} else {
			t, err := s.templateFor(ctx, *in.TemplateSlug)
			if err != nil {
				return sess, err
			}
			if len(t.Frame.Slots) != sess.PhotoCount {
				return sess, apperr.Invalid(fmt.Sprintf("That template needs %d photos and this session has %d.", len(t.Frame.Slots), sess.PhotoCount))
			}
			templateID, mode = &t.ID, t.Mode
		}
	}
	if in.BackdropID != nil {
		if *in.BackdropID == 0 {
			backdropID = nil
		} else {
			backdropID = in.BackdropID
		}
	}
	if err := s.sessions.UpdateSelection(ctx, sess.ID, templateID, backdropID, mode); err != nil {
		return sess, err
	}
	if title != sess.Title {
		if err := s.sessions.SetTitle(ctx, sess.ID, title); err != nil {
			return sess, err
		}
	}
	photos := sess.Photos
	updated, _, err := s.sessions.Get(ctx, sess.ID)
	updated.Photos = photos
	return updated, err
}

func (s *SessionService) AddPhoto(ctx context.Context, sess models.PhotoSession, slot int, data []byte) (models.Photo, error) {
	if slot < 0 || slot >= sess.PhotoCount {
		return models.Photo{}, apperr.Invalid(fmt.Sprintf("This session has %d photo slots.", sess.PhotoCount))
	}
	settings, err := s.settings.Public(ctx)
	if err != nil {
		return models.Photo{}, err
	}
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	if !allowsImage(settings.AllowedImageFormats, http.DetectContentType(head)) {
		return models.Photo{}, apperr.Invalid("That image format is turned off. Use JPEG, PNG or WebP.")
	}
	proc, err := processPhoto(data)
	if err != nil {
		return models.Photo{}, err
	}
	id := randHex(16)
	p := models.Photo{ID: id, SlotIndex: slot, Width: proc.Width, Height: proc.Height, OriginalKey: "original/" + id + ".jpg", PreviewKey: "preview/" + id + ".jpg", SizeBytes: uint64(len(proc.Original))}
	if err := s.files.Put(ctx, p.OriginalKey, bytes.NewReader(proc.Original)); err != nil {
		return p, err
	}
	if err := s.files.Put(ctx, p.PreviewKey, bytes.NewReader(proc.Preview)); err != nil {
		_ = s.files.Delete(ctx, p.OriginalKey)
		return p, err
	}
	old, err := s.sessions.ReplacePhoto(ctx, sess.ID, p)
	if err != nil {
		s.removeFiles(ctx, p)
		return p, err
	}
	if old != nil {
		s.removeFiles(ctx, *old)
	}
	p.CreatedAt = time.Now().UTC()
	p.ResolveURLs(sess.ID)
	return p, nil
}

func (s *SessionService) DeletePhoto(ctx context.Context, sess models.PhotoSession, photoID string) error {
	p, err := s.sessions.DeletePhoto(ctx, sess.ID, photoID)
	if err != nil {
		return err
	}
	s.removeFiles(ctx, p)
	return nil
}

// DeleteSession removes the session, its photos and their files right away.
func (s *SessionService) DeleteSession(ctx context.Context, sess models.PhotoSession) error {
	exportKey, previewKey, _ := s.comps.ExportKeys(ctx, sess.ID)
	if err := s.sessions.Delete(ctx, sess.ID); err != nil {
		return err
	}
	for _, k := range []*string{exportKey, previewKey} {
		if k != nil {
			if err := s.files.Delete(ctx, *k); err != nil {
				slog.Warn("export file not removed", "key", *k, "error", err)
			}
		}
	}
	for _, p := range sess.Photos {
		s.removeFiles(ctx, p)
	}
	return nil
}

func (s *SessionService) OpenPhoto(ctx context.Context, sess models.PhotoSession, photoID, variant string) (io.ReadCloser, error) {
	p, err := s.sessions.Photo(ctx, sess.ID, photoID)
	if err != nil {
		return nil, err
	}
	key := p.PreviewKey
	if variant == "original" {
		key = p.OriginalKey
	}
	rc, err := s.files.Open(ctx, key)
	if err != nil {
		return nil, apperr.ErrNotFound
	}
	return rc, nil
}

func (s *SessionService) removeFiles(ctx context.Context, p models.Photo) {
	for _, k := range []string{p.OriginalKey, p.PreviewKey} {
		if err := s.files.Delete(ctx, k); err != nil {
			slog.Warn("photo file not removed", "key", k, "error", err)
		}
	}
}

// CreateGroup starts the session that holds a room's photos. Its token goes to the host only.
func (s *SessionService) CreateGroup(ctx context.Context, perPerson, countdown int) (models.PhotoSession, string, error) {
	settings, err := s.settings.Public(ctx)
	if err != nil {
		return models.PhotoSession{}, "", err
	}
	now := time.Now().UTC()
	sess := models.PhotoSession{ID: randHex(16), Kind: "group", Mode: "strip", PhotoCount: perPerson, CountdownSeconds: countdown, Status: "active",
		CreatedAt: now, ExpiresAt: now.Add(time.Duration(settings.PhotoRetentionHours) * time.Hour), Photos: []models.Photo{}}
	token, err := newToken()
	if err != nil {
		return sess, "", err
	}
	if err := s.sessions.Create(ctx, sess, hashToken(token)); err != nil {
		return sess, "", err
	}
	return sess, token, nil
}

// RemovePhotos deletes photos by id, rows and files.
func (s *SessionService) RemovePhotos(ctx context.Context, sessionID string, ids []string) {
	for _, id := range ids {
		if p, err := s.sessions.DeletePhoto(ctx, sessionID, id); err == nil {
			s.removeFiles(ctx, p)
		}
	}
}
