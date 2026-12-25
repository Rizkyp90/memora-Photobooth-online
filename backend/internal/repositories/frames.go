package repositories

import (
	"context"
	"database/sql"
	"strings"

	"memora/backend/internal/models"
)

type FrameRepository struct{ db *sql.DB }

func NewFrameRepository(db *sql.DB) *FrameRepository { return &FrameRepository{db: db} }

const frameSelect = "SELECT id, slug, title, canvas_width, canvas_height, border_width, slot_spacing, background_color, is_active FROM frames"

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

func scanFrame(s rowScanner) (models.Frame, error) {
	var f models.Frame
	err := s.Scan(&f.ID, &f.Slug, &f.Title, &f.CanvasWidth, &f.CanvasHeight, &f.BorderWidth, &f.SlotSpacing, &f.BackgroundColor, &f.IsActive)
	f.Slots = []models.FrameSlot{}
	return f, err
}

func (r *FrameRepository) List(ctx context.Context, activeOnly bool) ([]models.Frame, error) {
	q := frameSelect
	if activeOnly {
		q += " WHERE is_active = 1"
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY title")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Frame{}
	for rows.Next() {
		f, err := scanFrame(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, r.attachSlots(ctx, out)
}

func (r *FrameRepository) Get(ctx context.Context, id uint64) (models.Frame, error) {
	f, err := scanFrame(r.db.QueryRowContext(ctx, frameSelect+" WHERE id = ?", id))
	if err != nil {
		return f, mapErr(err)
	}
	list := []models.Frame{f}
	if err := r.attachSlots(ctx, list); err != nil {
		return f, err
	}
	return list[0], nil
}

// GetMany returns frames keyed by id, with slots.
func (r *FrameRepository) GetMany(ctx context.Context, ids []uint64) (map[uint64]models.Frame, error) {
	out := map[uint64]models.Frame{}
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx, frameSelect+" WHERE id IN ("+placeholders(len(ids))+")", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Frame{}
	for rows.Next() {
		f, err := scanFrame(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachSlots(ctx, list); err != nil {
		return nil, err
	}
	for _, f := range list {
		out[f.ID] = f
	}
	return out, nil
}

func (r *FrameRepository) attachSlots(ctx context.Context, frames []models.Frame) error {
	if len(frames) == 0 {
		return nil
	}
	idx := map[uint64]int{}
	args := make([]any, len(frames))
	for i, f := range frames {
		idx[f.ID] = i
		args[i] = f.ID
	}
	rows, err := r.db.QueryContext(ctx,
		"SELECT frame_id, x, y, width, height, rotation, aspect_ratio FROM frame_slots WHERE frame_id IN ("+placeholders(len(frames))+") ORDER BY frame_id, slot_index", args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var fid uint64
		var s models.FrameSlot
		if err := rows.Scan(&fid, &s.X, &s.Y, &s.Width, &s.Height, &s.Rotation, &s.AspectRatio); err != nil {
			return err
		}
		i := idx[fid]
		frames[i].Slots = append(frames[i].Slots, s)
	}
	return rows.Err()
}

func insertSlots(ctx context.Context, tx *sql.Tx, frameID uint64, slots []models.FrameSlot) error {
	for i, s := range slots {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO frame_slots (frame_id, slot_index, x, y, width, height, rotation, aspect_ratio) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			frameID, i, s.X, s.Y, s.Width, s.Height, s.Rotation, s.AspectRatio); err != nil {
			return err
		}
	}
	return nil
}

func (r *FrameRepository) Create(ctx context.Context, slug string, in models.FrameInput, active bool) (uint64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx,
		"INSERT INTO frames (slug, title, canvas_width, canvas_height, border_width, slot_spacing, background_color, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		slug, in.Title, in.CanvasWidth, in.CanvasHeight, in.BorderWidth, in.SlotSpacing, in.BackgroundColor, active)
	if err != nil {
		return 0, mapErr(err)
	}
	lid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := insertSlots(ctx, tx, uint64(lid), in.Slots); err != nil {
		return 0, mapErr(err)
	}
	return uint64(lid), tx.Commit()
}

func (r *FrameRepository) Update(ctx context.Context, id uint64, in models.FrameInput, active bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := affected(tx.ExecContext(ctx,
		"UPDATE frames SET title = ?, canvas_width = ?, canvas_height = ?, border_width = ?, slot_spacing = ?, background_color = ?, is_active = ? WHERE id = ?",
		in.Title, in.CanvasWidth, in.CanvasHeight, in.BorderWidth, in.SlotSpacing, in.BackgroundColor, active, id)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM frame_slots WHERE frame_id = ?", id); err != nil {
		return err
	}
	if err := insertSlots(ctx, tx, id, in.Slots); err != nil {
		return mapErr(err)
	}
	return tx.Commit()
}

// Delete also unpublishes templates that relied on the frame, because a published
// template without a frame cannot be used.
func (r *FrameRepository) Delete(ctx context.Context, id uint64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE templates SET is_published = 0 WHERE frame_id = ?", id); err != nil {
		return err
	}
	if err := affected(tx.ExecContext(ctx, "DELETE FROM frames WHERE id = ?", id)); err != nil {
		return err
	}
	return tx.Commit()
}
