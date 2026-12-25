package repositories

import (
	"context"
	"database/sql"
	"time"

	"memora/backend/internal/rooms"
)

type RoomRepository struct{ db *sql.DB }

func NewRoomRepository(db *sql.DB) *RoomRepository { return &RoomRepository{db: db} }

// Insert stores the room itself. Participant names and presence are never written.
func (r *RoomRepository) Insert(ctx context.Context, rec rooms.Record, code string, capacity int, sessionID, hostID, hostTokenHash string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO photobooth_rooms (id, code, capacity, status, is_locked, photos_per_person, countdown_seconds, session_id, host_participant_id, host_token_hash, last_activity_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, code, capacity, string(rec.Status), rec.Locked, rec.PerPerson, rec.Countdown, sessionID, hostID, hostTokenHash, rec.LastActivity.UTC(), rec.ExpiresAt.UTC())
	return mapErr(err)
}

func (r *RoomRepository) Sync(ctx context.Context, rec rooms.Record) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE photobooth_rooms SET status = ?, is_locked = ?, photos_per_person = ?, countdown_seconds = ?, last_activity_at = ?, expires_at = ? WHERE id = ?",
		string(rec.Status), rec.Locked, rec.PerPerson, rec.Countdown, rec.LastActivity.UTC(), rec.ExpiresAt.UTC(), rec.ID)
	return err
}

// CloseActive runs at startup. Live room state is in memory, so rooms that were
// open when the server stopped cannot continue.
func (r *RoomRepository) CloseActive(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx, "UPDATE photobooth_rooms SET status = 'closed', last_activity_at = ? WHERE status IN ('waiting','capturing','composing')", time.Now().UTC())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
