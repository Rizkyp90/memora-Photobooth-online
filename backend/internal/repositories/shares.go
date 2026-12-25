package repositories

import (
	"context"
	"database/sql"
	"time"

	"memora/backend/internal/models"
)

type ShareRepository struct{ db *sql.DB }

func NewShareRepository(db *sql.DB) *ShareRepository { return &ShareRepository{db: db} }

func scanShare(s rowScanner) (models.Share, error) {
	var sh models.Share
	var caption sql.NullString
	g := &sh.Guestbook
	err := s.Scan(&sh.ID, &caption, &sh.Visibility, &sh.ExpiresAt, &sh.RevokedAt, &sh.CreatedAt,
		&g.Enabled, &g.Public, &g.AllowAnonymous, &g.AcceptingMessages, &g.Blocked)
	sh.Caption = caption.String
	sh.Active = sh.RevokedAt == nil && sh.ExpiresAt.After(time.Now())
	return sh, err
}

const shareCols = "id, caption, visibility, expires_at, revoked_at, created_at, guestbook_enabled, guestbook_public, allow_anonymous, accepting_messages, guestbook_blocked"

// Create makes a new link and turns off earlier ones, so a composition has one live link.
// The guestbook belongs to the picture, so its settings and messages move to the new link.
func (r *ShareRepository) Create(ctx context.Context, compositionID, id, tokenHash, caption, visibility string, expires time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE shared_links SET revoked_at = UTC_TIMESTAMP(3) WHERE composition_id = ? AND revoked_at IS NULL", compositionID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO shared_links (id, token_hash, composition_id, caption, visibility, expires_at) VALUES (?, ?, ?, NULLIF(?, ''), ?, ?)",
		id, tokenHash, compositionID, caption, visibility, expires); err != nil {
		return mapErr(err)
	}
	// Copy the settings of the previous link, if there was one.
	if _, err := tx.ExecContext(ctx,
		`UPDATE shared_links n JOIN (
		   SELECT guestbook_enabled, guestbook_public, allow_anonymous, accepting_messages, guestbook_blocked
		   FROM shared_links WHERE composition_id = ? AND id <> ? ORDER BY created_at DESC LIMIT 1
		 ) p
		 SET n.guestbook_enabled = p.guestbook_enabled, n.guestbook_public = p.guestbook_public,
		     n.allow_anonymous = p.allow_anonymous, n.accepting_messages = p.accepting_messages,
		     n.guestbook_blocked = p.guestbook_blocked
		 WHERE n.id = ?`, compositionID, id, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE guestbook_entries e JOIN shared_links sl ON sl.id = e.shared_link_id SET e.shared_link_id = ? WHERE sl.composition_id = ?",
		id, compositionID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *ShareRepository) List(ctx context.Context, compositionID string) ([]models.Share, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+shareCols+" FROM shared_links WHERE composition_id = ? ORDER BY created_at DESC LIMIT 20", compositionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Share{}
	for rows.Next() {
		s, err := scanShare(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *ShareRepository) Get(ctx context.Context, compositionID, id string) (models.Share, error) {
	s, err := scanShare(r.db.QueryRowContext(ctx, "SELECT "+shareCols+" FROM shared_links WHERE composition_id = ? AND id = ?", compositionID, id))
	return s, mapErr(err)
}

func (r *ShareRepository) Update(ctx context.Context, compositionID, id, caption, visibility string) error {
	return affected(r.db.ExecContext(ctx, "UPDATE shared_links SET caption = NULLIF(?, ''), visibility = ? WHERE composition_id = ? AND id = ? AND revoked_at IS NULL", caption, visibility, compositionID, id))
}

func (r *ShareRepository) UpdateGuestbook(ctx context.Context, compositionID, id string, g models.GuestbookSettings) error {
	return affected(r.db.ExecContext(ctx,
		"UPDATE shared_links SET guestbook_enabled = ?, guestbook_public = ?, allow_anonymous = ?, accepting_messages = ? WHERE composition_id = ? AND id = ? AND revoked_at IS NULL",
		g.Enabled, g.Public, g.AllowAnonymous, g.AcceptingMessages, compositionID, id))
}

// HasLive says whether a composition has a link that still works.
func (r *ShareRepository) HasLive(ctx context.Context, compositionID string) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM shared_links WHERE composition_id = ? AND revoked_at IS NULL AND expires_at > UTC_TIMESTAMP(3)", compositionID).Scan(&n)
	return n > 0, err
}

func (r *ShareRepository) Revoke(ctx context.Context, compositionID, id string) error {
	return affected(r.db.ExecContext(ctx, "UPDATE shared_links SET revoked_at = COALESCE(revoked_at, UTC_TIMESTAMP(3)) WHERE composition_id = ? AND id = ?", compositionID, id))
}

func (r *ShareRepository) ByTokenHash(ctx context.Context, hash string) (models.ShareRecord, error) {
	var rec models.ShareRecord
	var caption sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT sl.id, sl.caption, sl.visibility, sl.expires_at, sl.revoked_at, sl.created_at,
		        sl.guestbook_enabled, sl.guestbook_public, sl.allow_anonymous, sl.accepting_messages, sl.guestbook_blocked,
		        c.id, c.session_id, COALESCE(ps.title, ''), c.export_key, c.preview_key
		 FROM shared_links sl JOIN compositions c ON c.id = sl.composition_id
		 JOIN photo_sessions ps ON ps.id = c.session_id WHERE sl.token_hash = ?`, hash).
		Scan(&rec.ID, &caption, &rec.Visibility, &rec.ExpiresAt, &rec.RevokedAt, &rec.CreatedAt,
			&rec.Guestbook.Enabled, &rec.Guestbook.Public, &rec.Guestbook.AllowAnonymous, &rec.Guestbook.AcceptingMessages, &rec.Guestbook.Blocked,
			&rec.CompositionID, &rec.SessionID, &rec.SessionTitle, &rec.ExportKey, &rec.PreviewKey)
	rec.Caption = caption.String
	rec.Active = rec.RevokedAt == nil && rec.ExpiresAt.After(time.Now())
	return rec, mapErr(err)
}
