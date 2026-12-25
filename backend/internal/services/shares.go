package services

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"io"
	"net/http"
	"time"
	"unicode/utf8"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
	"memora/backend/internal/storage"
)

const (
	maxExportSide   = 6000
	maxExportPixels = 30_000_000
	exportPreview   = 900
)

// ShareService stores finished results and hands out share links.
type ShareService struct {
	compositions *repositories.CompositionRepository
	sessions     *repositories.SessionRepository
	shares       *repositories.ShareRepository
	files        storage.Store
	settings     *SettingsService
}

func NewShareService(c *repositories.CompositionRepository, s *repositories.SessionRepository, sh *repositories.ShareRepository, files storage.Store, settings *SettingsService) *ShareService {
	return &ShareService{compositions: c, sessions: s, shares: sh, files: files, settings: settings}
}

// SaveExport stores the final image the browser rendered, plus a smaller preview.
func (s *ShareService) SaveExport(ctx context.Context, sess models.PhotoSession, data []byte) error {
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	ext := ".jpg"
	switch http.DetectContentType(head) {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
	default:
		return apperr.Invalid("The result must be a PNG or JPEG image.")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 100 || cfg.Height < 100 || cfg.Width > maxExportSide || cfg.Height > maxExportSide || cfg.Width*cfg.Height > maxExportPixels {
		return apperr.Invalid("That image has an unsupported size.")
	}
	if _, err := s.compositions.Get(ctx, sess.ID); err != nil {
		return apperr.Invalid("Save your design before sharing it.")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return apperr.Invalid("That image could not be read.")
	}
	preview, err := encodeJPEG(fitWithin(src, exportPreview), 82)
	if err != nil {
		return err
	}

	id := randHex(16)
	exportKey, previewKey := "compositions/"+id+ext, "compositions/"+randHex(16)+".jpg"
	if err := s.files.Put(ctx, exportKey, bytes.NewReader(data)); err != nil {
		return err
	}
	if err := s.files.Put(ctx, previewKey, bytes.NewReader(preview)); err != nil {
		_ = s.files.Delete(ctx, exportKey)
		return err
	}
	oldExport, oldPreview, _ := s.compositions.ExportKeys(ctx, sess.ID)
	if err := s.compositions.SetExport(ctx, sess.ID, exportKey, previewKey); err != nil {
		_ = s.files.Delete(ctx, exportKey)
		_ = s.files.Delete(ctx, previewKey)
		return err
	}
	for _, k := range []*string{oldExport, oldPreview} {
		if k != nil {
			_ = s.files.Delete(ctx, *k)
		}
	}
	return nil
}

func (s *ShareService) OwnerExport(ctx context.Context, sess models.PhotoSession, variant string) (io.ReadCloser, string, error) {
	export, preview, err := s.compositions.ExportKeys(ctx, sess.ID)
	if err != nil {
		return nil, "", err
	}
	return s.openKey(ctx, pick(variant, export, preview))
}

func pick(variant string, export, preview *string) *string {
	if variant == "full" {
		return export
	}
	return preview
}

func (s *ShareService) openKey(ctx context.Context, key *string) (io.ReadCloser, string, error) {
	if key == nil {
		return nil, "", apperr.ErrNotFound
	}
	rc, err := s.files.Open(ctx, *key)
	if err != nil {
		return nil, "", apperr.ErrNotFound
	}
	mime := "image/jpeg"
	if len(*key) > 4 && (*key)[len(*key)-4:] == ".png" {
		mime = "image/png"
	}
	return rc, mime, nil
}

func validShareFields(in models.ShareInput) (string, string, error) {
	caption, visibility := "", "public"
	if in.Caption != nil {
		var err error
		if caption, err = optionalText("Caption", *in.Caption, 200); err != nil {
			return "", "", err
		}
	}
	if in.Visibility != nil {
		visibility = *in.Visibility
	}
	if visibility != "public" && visibility != "private" {
		return "", "", apperr.Invalid("Choose public or private.")
	}
	if utf8.RuneCountInString(caption) > 200 {
		return "", "", apperr.Invalid("Caption can be at most 200 characters.")
	}
	return caption, visibility, nil
}

// Create returns the new share and its secret token. The token is shown once.
func (s *ShareService) Create(ctx context.Context, sess models.PhotoSession, in models.ShareInput) (models.Share, string, error) {
	comp, err := s.compositions.Get(ctx, sess.ID)
	if err != nil || !comp.HasExport {
		return models.Share{}, "", apperr.Invalid("Create the final image before sharing.")
	}
	caption, visibility, err := validShareFields(in)
	if err != nil {
		return models.Share{}, "", err
	}
	settings, err := s.settings.Public(ctx)
	if err != nil {
		return models.Share{}, "", err
	}
	token, err := newToken()
	if err != nil {
		return models.Share{}, "", err
	}
	id := randHex(16)
	expires := time.Now().UTC().Add(time.Duration(settings.ShareRetentionDays) * 24 * time.Hour)
	if err := s.shares.Create(ctx, comp.ID, id, hashToken(token), caption, visibility, expires); err != nil {
		return models.Share{}, "", err
	}
	// The result must outlive the link, so the session is kept at least as long.
	_ = s.sessions.ExtendExpiry(ctx, sess.ID, expires)
	share, err := s.shares.Get(ctx, comp.ID, id)
	return share, token, err
}

func (s *ShareService) List(ctx context.Context, sess models.PhotoSession) ([]models.Share, error) {
	comp, err := s.compositions.Get(ctx, sess.ID)
	if err != nil {
		return []models.Share{}, nil
	}
	return s.shares.List(ctx, comp.ID)
}

func (s *ShareService) Update(ctx context.Context, sess models.PhotoSession, id string, in models.ShareInput) (models.Share, error) {
	comp, err := s.compositions.Get(ctx, sess.ID)
	if err != nil {
		return models.Share{}, err
	}
	cur, err := s.shares.Get(ctx, comp.ID, id)
	if err != nil {
		return cur, err
	}
	if in.Caption == nil {
		in.Caption = &cur.Caption
	}
	if in.Visibility == nil {
		in.Visibility = &cur.Visibility
	}
	caption, visibility, err := validShareFields(in)
	if err != nil {
		return cur, err
	}
	if err := s.shares.Update(ctx, comp.ID, id, caption, visibility); err != nil {
		return cur, err
	}
	if g := in.Guestbook; g != nil {
		next := cur.Guestbook
		next.Enabled = flag(g.Enabled, next.Enabled)
		next.Public = flag(g.Public, next.Public)
		next.AllowAnonymous = flag(g.AllowAnonymous, next.AllowAnonymous)
		next.AcceptingMessages = flag(g.AcceptingMessages, next.AcceptingMessages)
		if err := s.shares.UpdateGuestbook(ctx, comp.ID, id, next); err != nil {
			return cur, err
		}
	}
	return s.shares.Get(ctx, comp.ID, id)
}

func (s *ShareService) Revoke(ctx context.Context, sess models.PhotoSession, id string) error {
	comp, err := s.compositions.Get(ctx, sess.ID)
	if err != nil {
		return err
	}
	return s.shares.Revoke(ctx, comp.ID, id)
}

// Resolve finds a live share by its token. isOwner says whether the visitor holds
// the session cookie, which is what lets the owner see their own private link.
func (s *ShareService) Resolve(ctx context.Context, token string, isOwner func(sessionID string) bool) (models.ShareRecord, error) {
	if len(token) < 20 || len(token) > 80 {
		return models.ShareRecord{}, apperr.ErrNotFound
	}
	rec, err := s.shares.ByTokenHash(ctx, hashToken(token))
	if err != nil {
		return rec, err
	}
	if !rec.Active || rec.ExportKey == nil {
		return rec, apperr.ErrGone
	}
	if rec.Visibility == "private" && !isOwner(rec.SessionID) {
		return rec, apperr.ErrPrivate
	}
	return rec, nil
}

func (s *ShareService) OpenShared(ctx context.Context, rec models.ShareRecord, variant string) (io.ReadCloser, string, error) {
	return s.openKey(ctx, pick(variant, rec.ExportKey, rec.PreviewKey))
}

func publicShare(token string, rec models.ShareRecord) models.PublicShare {
	base := fmt.Sprintf("/api/shares/%s/image", token)
	return models.PublicShare{Title: rec.SessionTitle, Guestbook: rec.Guestbook.Enabled && !rec.Guestbook.Blocked, Caption: rec.Caption, Visibility: rec.Visibility, CreatedAt: rec.CreatedAt, ExpiresAt: rec.ExpiresAt, ImageURL: base + "?variant=full", PreviewURL: base + "?variant=preview"}
}

func PublicShareOf(token string, rec models.ShareRecord) models.PublicShare {
	return publicShare(token, rec)
}
