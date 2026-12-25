package repositories

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"memora/backend/internal/models"
)

// AdminRepository holds the read and delete queries the admin dashboard needs.
// Room display names are never stored, so they do not appear here.
type AdminRepository struct{ db *sql.DB }

func NewAdminRepository(db *sql.DB) *AdminRepository { return &AdminRepository{db: db} }

func (r *AdminRepository) PopularTemplates(ctx context.Context, limit int) ([]models.PopularTemplate, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.slug, t.title, t.mode, COALESCE(c.name, ''), t.uses_count, t.is_published
		 FROM templates t LEFT JOIN categories c ON c.id = t.category_id
		 ORDER BY t.uses_count DESC, t.id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.PopularTemplate{}
	for rows.Next() {
		var t models.PopularTemplate
		if err := rows.Scan(&t.ID, &t.Slug, &t.Title, &t.Mode, &t.Category, &t.Uses, &t.Published); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// adminSessionCols keeps the gallery query and its scanner in step.
const adminSessionCols = `ps.id, ps.kind, ps.mode, COALESCE(ps.title, ''), ps.status,
	(SELECT COUNT(*) FROM photos pc WHERE pc.session_id = ps.id),
	(SELECT COALESCE(SUM(p.size_bytes), 0) FROM photos p WHERE p.session_id = ps.id),
	EXISTS(SELECT 1 FROM compositions c WHERE c.session_id = ps.id AND c.export_key IS NOT NULL),
	(SELECT COUNT(*) FROM shared_links sl JOIN compositions c2 ON c2.id = sl.composition_id
	  WHERE c2.session_id = ps.id AND sl.revoked_at IS NULL AND sl.expires_at > UTC_TIMESTAMP(3)),
	COALESCE((SELECT r.code FROM photobooth_rooms r WHERE r.session_id = ps.id ORDER BY r.created_at DESC LIMIT 1), ''),
	ps.created_at, ps.expires_at`

func scanAdminSessions(rows *sql.Rows) ([]models.AdminSession, error) {
	out := []models.AdminSession{}
	for rows.Next() {
		var s models.AdminSession
		if err := rows.Scan(&s.ID, &s.Kind, &s.Mode, &s.Title, &s.Status, &s.PhotoCount, &s.PhotoBytes,
			&s.HasExport, &s.LiveShares, &s.RoomCode, &s.CreatedAt, &s.ExpiresAt); err != nil {
			return nil, err
		}
		s.Expired = !s.ExpiresAt.After(time.Now())
		out = append(out, s)
	}
	return out, rows.Err()
}

// Sessions lists stored sessions. Filter is all, solo, group, finished or expired.
func (r *AdminRepository) Sessions(ctx context.Context, filter string, limit int) ([]models.AdminSession, error) {
	where := ""
	switch filter {
	case "solo":
		where = " WHERE ps.kind = 'solo'"
	case "group":
		where = " WHERE ps.kind = 'group'"
	case "expired":
		where = " WHERE ps.expires_at <= UTC_TIMESTAMP(3)"
	case "finished":
		where = " WHERE EXISTS(SELECT 1 FROM compositions c WHERE c.session_id = ps.id AND c.export_key IS NOT NULL)"
	}
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+adminSessionCols+" FROM photo_sessions ps"+where+" ORDER BY ps.created_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAdminSessions(rows)
}

// SessionFileKeys returns every stored object that belongs to a session.
func (r *AdminRepository) SessionFileKeys(ctx context.Context, id string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT original_key, preview_key FROM photos WHERE session_id = ?
		 UNION ALL
		 SELECT export_key, preview_key FROM compositions WHERE session_id = ? AND export_key IS NOT NULL`, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var a, b sql.NullString
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		for _, k := range []sql.NullString{a, b} {
			if k.Valid && k.String != "" {
				keys = append(keys, k.String)
			}
		}
	}
	return keys, rows.Err()
}

// DeleteSession removes the session and everything hanging from it by cascade.
func (r *AdminRepository) DeleteSession(ctx context.Context, id string) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM photo_sessions WHERE id = ?", id))
}

// RoomHistory lists the most recent rooms with how many people submitted photos.
func (r *AdminRepository) RoomHistory(ctx context.Context, limit int) ([]models.AdminRoomRecord, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT r.code, r.status, r.capacity, r.photos_per_person, r.countdown_seconds, r.is_locked,
		        COALESCE(r.session_id, ''), (SELECT COUNT(*) FROM room_submissions rs WHERE rs.room_id = r.id),
		        r.created_at, r.last_activity_at, r.expires_at
		 FROM photobooth_rooms r ORDER BY r.created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.AdminRoomRecord{}
	for rows.Next() {
		var m models.AdminRoomRecord
		if err := rows.Scan(&m.Code, &m.Status, &m.Capacity, &m.PhotosPerPerson, &m.CountdownSeconds, &m.Locked,
			&m.SessionID, &m.Submissions, &m.CreatedAt, &m.LastActivityAt, &m.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CloseRoomRecord marks a room that has no live state left as closed.
func (r *AdminRepository) CloseRoomRecord(ctx context.Context, code string) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		"UPDATE photobooth_rooms SET status = 'closed' WHERE code = ? AND status IN ('waiting','capturing','composing')", code)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ExpiredSessionCount is used by the dashboard and the cleanup preview.
func (r *AdminRepository) ExpiredSessionCount(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM photo_sessions WHERE expires_at <= UTC_TIMESTAMP(3)").Scan(&n)
	return n, err
}

// PurgeTarget is a session that is past its retention time.
type PurgeTarget struct{ ID string }

func (r *AdminRepository) ExpiredSessionIDs(ctx context.Context, limit int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id FROM photo_sessions WHERE expires_at <= UTC_TIMESTAMP(3) ORDER BY expires_at LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// FileKeysFor returns the stored objects of many sessions at once.
func (r *AdminRepository) FileKeysFor(ctx context.Context, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	ph := "?" + strings.Repeat(",?", len(ids)-1)
	rows, err := r.db.QueryContext(ctx,
		`SELECT original_key, preview_key FROM photos WHERE session_id IN (`+ph+`)
		 UNION ALL
		 SELECT export_key, preview_key FROM compositions WHERE session_id IN (`+ph+`) AND export_key IS NOT NULL`,
		append(args, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var a, b sql.NullString
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		for _, k := range []sql.NullString{a, b} {
			if k.Valid && k.String != "" {
				keys = append(keys, k.String)
			}
		}
	}
	return keys, rows.Err()
}

func (r *AdminRepository) DeleteSessions(ctx context.Context, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	res, err := r.db.ExecContext(ctx,
		"DELETE FROM photo_sessions WHERE id IN (?"+strings.Repeat(",?", len(ids)-1)+")", args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// PurgeShares removes links that were revoked or have expired. Messages attached
// to them go with them; a live link never matches.
func (r *AdminRepository) PurgeShares(ctx context.Context, limit int) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"DELETE FROM shared_links WHERE revoked_at IS NOT NULL OR expires_at <= UTC_TIMESTAMP(3) LIMIT ?", limit)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// PurgeRooms removes room rows that expired at least grace minutes ago and are
// not live in memory.
func (r *AdminRepository) PurgeRooms(ctx context.Context, liveCodes []string, graceMinutes, limit int) (int64, error) {
	q := "DELETE FROM photobooth_rooms WHERE expires_at < UTC_TIMESTAMP(3) - INTERVAL ? MINUTE"
	args := []any{graceMinutes}
	if len(liveCodes) > 0 {
		q += " AND code NOT IN (?" + strings.Repeat(",?", len(liveCodes)-1) + ")"
		for _, c := range liveCodes {
			args = append(args, c)
		}
	}
	res, err := r.db.ExecContext(ctx, q+" LIMIT ?", append(args, limit)...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *AdminRepository) PendingCounts(ctx context.Context) (sessions int, rooms int, shares int, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM photo_sessions WHERE expires_at <= UTC_TIMESTAMP(3)),
		(SELECT COUNT(*) FROM photobooth_rooms WHERE expires_at < UTC_TIMESTAMP(3) - INTERVAL 10 MINUTE),
		(SELECT COUNT(*) FROM shared_links WHERE revoked_at IS NOT NULL OR expires_at <= UTC_TIMESTAMP(3))`).
		Scan(&sessions, &rooms, &shares)
	return
}
