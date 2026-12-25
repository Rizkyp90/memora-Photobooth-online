package repositories

import (
	"context"
	"database/sql"
	"time"

	"memora/backend/internal/models"
)

type SessionRepository struct{ db *sql.DB }

func NewSessionRepository(db *sql.DB) *SessionRepository { return &SessionRepository{db: db} }

func (r *SessionRepository) Create(ctx context.Context, s models.PhotoSession, tokenHash string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO photo_sessions (id, access_token_hash, kind, mode, template_id, backdrop_id, countdown_seconds, photo_count, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, tokenHash, s.Kind, s.Mode, s.TemplateID, s.BackdropID, s.CountdownSeconds, s.PhotoCount, s.ExpiresAt)
	return mapErr(err)
}

// Get returns a session that has not expired, together with its token hash.
func (r *SessionRepository) Get(ctx context.Context, id string) (models.PhotoSession, string, error) {
	var s models.PhotoSession
	var hash string
	err := r.db.QueryRowContext(ctx,
		`SELECT ps.id, ps.access_token_hash, ps.kind, COALESCE(ps.title, ''), ps.mode, ps.template_id, t.slug, ps.backdrop_id, ps.countdown_seconds,
		        ps.photo_count, ps.status, ps.created_at, ps.expires_at, r.code, r.photos_per_person
		 FROM photo_sessions ps LEFT JOIN templates t ON t.id = ps.template_id
		 LEFT JOIN photobooth_rooms r ON r.session_id = ps.id
		 WHERE ps.id = ? AND ps.expires_at > UTC_TIMESTAMP(3)`, id).
		Scan(&s.ID, &hash, &s.Kind, &s.Title, &s.Mode, &s.TemplateID, &s.TemplateSlug, &s.BackdropID, &s.CountdownSeconds,
			&s.PhotoCount, &s.Status, &s.CreatedAt, &s.ExpiresAt, &s.RoomCode, &s.PerPerson)
	s.Photos = []models.Photo{}
	return s, hash, mapErr(err)
}

func (r *SessionRepository) UpdateSelection(ctx context.Context, id string, templateID, backdropID *uint64, mode string) error {
	return affected(r.db.ExecContext(ctx,
		"UPDATE photo_sessions SET template_id = ?, backdrop_id = ?, mode = ?, last_active_at = UTC_TIMESTAMP(3) WHERE id = ?",
		templateID, backdropID, mode, id))
}

func (r *SessionRepository) SetTitle(ctx context.Context, id, title string) error {
	return affected(r.db.ExecContext(ctx, "UPDATE photo_sessions SET title = NULLIF(?, ''), last_active_at = UTC_TIMESTAMP(3) WHERE id = ?", title, id))
}

func (r *SessionRepository) Delete(ctx context.Context, id string) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM photo_sessions WHERE id = ?", id))
}

func (r *SessionRepository) Photos(ctx context.Context, sessionID string) ([]models.Photo, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, slot_index, participant_id, width, height, original_key, preview_key, size_bytes, created_at FROM photos WHERE session_id = ? ORDER BY slot_index", sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Photo{}
	for rows.Next() {
		var p models.Photo
		if err := rows.Scan(&p.ID, &p.SlotIndex, &p.ParticipantID, &p.Width, &p.Height, &p.OriginalKey, &p.PreviewKey, &p.SizeBytes, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.ResolveURLs(sessionID)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *SessionRepository) Photo(ctx context.Context, sessionID, photoID string) (models.Photo, error) {
	var p models.Photo
	err := r.db.QueryRowContext(ctx,
		"SELECT id, slot_index, participant_id, width, height, original_key, preview_key, size_bytes, created_at FROM photos WHERE session_id = ? AND id = ?", sessionID, photoID).
		Scan(&p.ID, &p.SlotIndex, &p.ParticipantID, &p.Width, &p.Height, &p.OriginalKey, &p.PreviewKey, &p.SizeBytes, &p.CreatedAt)
	p.ResolveURLs(sessionID)
	return p, mapErr(err)
}

// ReplacePhoto stores a photo in its slot. A previous photo in the same slot is
// removed and returned so the caller can delete its files.
func (r *SessionRepository) ReplacePhoto(ctx context.Context, sessionID string, p models.Photo) (*models.Photo, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var old *models.Photo
	var o models.Photo
	switch err := tx.QueryRowContext(ctx,
		"SELECT id, original_key, preview_key FROM photos WHERE session_id = ? AND slot_index = ? AND participant_id = ?", sessionID, p.SlotIndex, p.ParticipantID).
		Scan(&o.ID, &o.OriginalKey, &o.PreviewKey); err {
	case nil:
		old = &o
		if _, err := tx.ExecContext(ctx, "DELETE FROM photos WHERE id = ?", o.ID); err != nil {
			return nil, err
		}
	case sql.ErrNoRows:
	default:
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO photos (id, session_id, slot_index, participant_id, original_key, preview_key, mime_type, size_bytes, width, height) VALUES (?, ?, ?, ?, ?, ?, 'image/jpeg', ?, ?, ?)",
		p.ID, sessionID, p.SlotIndex, p.ParticipantID, p.OriginalKey, p.PreviewKey, p.SizeBytes, p.Width, p.Height); err != nil {
		return nil, mapErr(err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE photo_sessions SET last_active_at = UTC_TIMESTAMP(3) WHERE id = ?", sessionID); err != nil {
		return nil, err
	}
	return old, tx.Commit()
}

func (r *SessionRepository) DeletePhoto(ctx context.Context, sessionID, photoID string) (models.Photo, error) {
	p, err := r.Photo(ctx, sessionID, photoID)
	if err != nil {
		return p, err
	}
	if err := affected(r.db.ExecContext(ctx, "DELETE FROM photos WHERE id = ? AND session_id = ?", photoID, sessionID)); err != nil {
		return p, err
	}
	return p, nil
}

// ExtendExpiry only ever moves the expiry later.
func (r *SessionRepository) ExtendExpiry(ctx context.Context, id string, t time.Time) error {
	_, err := r.db.ExecContext(ctx, "UPDATE photo_sessions SET expires_at = GREATEST(expires_at, ?) WHERE id = ?", t, id)
	return err
}

// Renumber gives every photo of a group session one unique, ordered slot. Each
// participant's photos are updated from the highest slot down so the unique key never clashes.
func (r *SessionRepository) Renumber(ctx context.Context, sessionID string, slots map[string]int, order []string, total int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range order { // order is already highest slot first
		if _, err := tx.ExecContext(ctx, "UPDATE photos SET slot_index = ? WHERE id = ? AND session_id = ?", slots[id], id, sessionID); err != nil {
			return mapErr(err)
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE photo_sessions SET photo_count = ? WHERE id = ?", total, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}
