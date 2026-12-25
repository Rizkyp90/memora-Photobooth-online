package repositories

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"memora/backend/internal/models"
)

type GuestbookRepository struct{ db *sql.DB }

func NewGuestbookRepository(db *sql.DB) *GuestbookRepository { return &GuestbookRepository{db: db} }

const entryCols = "e.id, e.author_name, e.message, e.created_at, e.is_hidden, e.report_count"

// List returns the newest entries of one link, hidden ones only when asked.
func (r *GuestbookRepository) List(ctx context.Context, linkID string, includeHidden bool, limit int) ([]models.ModerationEntry, error) {
	q := "SELECT " + entryCols + " FROM guestbook_entries e WHERE e.shared_link_id = ?"
	if !includeHidden {
		q += " AND e.is_hidden = 0"
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY e.created_at DESC, e.id LIMIT ?", linkID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.ModerationEntry{}
	for rows.Next() {
		var e models.ModerationEntry
		if err := rows.Scan(&e.ID, &e.Author, &e.Message, &e.CreatedAt, &e.Hidden, &e.Reports); err != nil {
			return nil, err
		}
		e.Reactions = map[string]int{}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ptrs := make([]*models.ModerationEntry, len(out))
	for i := range out {
		ptrs[i] = &out[i]
	}
	return out, r.fillReactions(ctx, ptrs)
}

func (r *GuestbookRepository) fillReactions(ctx context.Context, entries []*models.ModerationEntry) error {
	if len(entries) == 0 {
		return nil
	}
	byID := map[string]*models.ModerationEntry{}
	args := make([]any, len(entries))
	for i, e := range entries {
		byID[e.ID], args[i] = e, e.ID
	}
	rows, err := r.db.QueryContext(ctx,
		"SELECT entry_id, emoji, reaction_count FROM guestbook_reactions WHERE entry_id IN (?"+strings.Repeat(",?", len(args)-1)+")", args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, emoji string
		var n int
		if err := rows.Scan(&id, &emoji, &n); err != nil {
			return err
		}
		byID[id].Reactions[emoji] = n
	}
	return rows.Err()
}

func (r *GuestbookRepository) Count(ctx context.Context, linkID string) (n int, err error) {
	err = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM guestbook_entries WHERE shared_link_id = ?", linkID).Scan(&n)
	return n, err
}

// Duplicate says whether the same words were posted under the same name since the given time.
func (r *GuestbookRepository) Duplicate(ctx context.Context, linkID, author, message string, since time.Time) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM guestbook_entries WHERE shared_link_id = ? AND author_name = ? AND message = ? AND created_at > ?",
		linkID, author, message, since).Scan(&n)
	return n > 0, err
}

func (r *GuestbookRepository) Create(ctx context.Context, linkID string, e models.GuestbookEntry) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO guestbook_entries (id, shared_link_id, author_name, message, created_at) VALUES (?, ?, ?, ?, ?)",
		e.ID, linkID, e.Author, e.Message, e.CreatedAt)
	return mapErr(err)
}

// React adds one to a counter of a visible entry of this link.
func (r *GuestbookRepository) React(ctx context.Context, linkID, entryID, emoji string) error {
	return affected(r.db.ExecContext(ctx,
		`INSERT INTO guestbook_reactions (entry_id, emoji, reaction_count)
		 SELECT id, ?, 1 FROM guestbook_entries WHERE id = ? AND shared_link_id = ? AND is_hidden = 0
		 ON DUPLICATE KEY UPDATE reaction_count = reaction_count + 1`, emoji, entryID, linkID))
}

func (r *GuestbookRepository) Report(ctx context.Context, linkID, entryID string) error {
	return affected(r.db.ExecContext(ctx,
		"UPDATE guestbook_entries SET report_count = LEAST(report_count + 1, 1000000) WHERE id = ? AND shared_link_id = ? AND is_hidden = 0", entryID, linkID))
}

func (r *GuestbookRepository) Delete(ctx context.Context, linkID, entryID string) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM guestbook_entries WHERE id = ? AND shared_link_id = ?", entryID, linkID))
}

// DeleteInComposition lets an owner remove a message of any link of their picture.
func (r *GuestbookRepository) DeleteInComposition(ctx context.Context, compositionID, entryID string) error {
	return affected(r.db.ExecContext(ctx,
		"DELETE e FROM guestbook_entries e JOIN shared_links sl ON sl.id = e.shared_link_id WHERE e.id = ? AND sl.composition_id = ?", entryID, compositionID))
}

// LatestLink returns the link that holds the messages of a composition.
func (r *GuestbookRepository) LatestLink(ctx context.Context, compositionID string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, "SELECT id FROM shared_links WHERE composition_id = ? ORDER BY created_at DESC LIMIT 1", compositionID).Scan(&id)
	return id, mapErr(err)
}

// ---- admin

// AdminList returns recent messages across all guestbooks. filter is all, reported or hidden.
func (r *GuestbookRepository) AdminList(ctx context.Context, filter string) ([]models.AdminGuestbookEntry, error) {
	q := "SELECT " + entryCols + `, sl.id, sl.guestbook_blocked, sl.revoked_at IS NULL AND sl.expires_at > UTC_TIMESTAMP(3)
		FROM guestbook_entries e JOIN shared_links sl ON sl.id = e.shared_link_id`
	switch filter {
	case "reported":
		q += " WHERE e.report_count > 0 ORDER BY e.report_count DESC, e.created_at DESC"
	case "hidden":
		q += " WHERE e.is_hidden = 1 ORDER BY e.created_at DESC"
	default:
		q += " ORDER BY e.created_at DESC"
	}
	rows, err := r.db.QueryContext(ctx, q+" LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.AdminGuestbookEntry{}
	for rows.Next() {
		var e models.AdminGuestbookEntry
		if err := rows.Scan(&e.ID, &e.Author, &e.Message, &e.CreatedAt, &e.Hidden, &e.Reports, &e.ShareID, &e.Blocked, &e.Live); err != nil {
			return nil, err
		}
		e.Reactions = map[string]int{}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ptrs := make([]*models.ModerationEntry, len(out))
	for i := range out {
		ptrs[i] = &out[i].ModerationEntry
	}
	return out, r.fillReactions(ctx, ptrs)
}

// SetHidden hides or restores a message. Restoring also clears its reports.
func (r *GuestbookRepository) SetHidden(ctx context.Context, entryID string, hidden bool) error {
	return affected(r.db.ExecContext(ctx,
		"UPDATE guestbook_entries SET is_hidden = ?, report_count = IF(?, report_count, 0) WHERE id = ?", hidden, hidden, entryID))
}

func (r *GuestbookRepository) AdminDelete(ctx context.Context, entryID string) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM guestbook_entries WHERE id = ?", entryID))
}

// SetBlocked blocks a guestbook for every link of the same picture.
func (r *GuestbookRepository) SetBlocked(ctx context.Context, linkID string, blocked bool) error {
	return affected(r.db.ExecContext(ctx,
		`UPDATE shared_links sl JOIN (SELECT composition_id FROM shared_links WHERE id = ?) t ON t.composition_id = sl.composition_id
		 SET sl.guestbook_blocked = ?`, linkID, blocked))
}
