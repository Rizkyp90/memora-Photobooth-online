package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type BackdropRepository struct{ db *sql.DB }

func NewBackdropRepository(db *sql.DB) *BackdropRepository { return &BackdropRepository{db: db} }

const backdropSelect = `SELECT b.id, b.category_id, c.name, b.title, COALESCE(b.description, ''), b.asset_id,
	b.thumbnail_asset_id, b.is_active, b.created_at
	FROM backdrops b LEFT JOIN categories c ON c.id = b.category_id`

func scanBackdrop(s rowScanner) (models.Backdrop, error) {
	var b models.Backdrop
	err := s.Scan(&b.ID, &b.CategoryID, &b.CategoryName, &b.Title, &b.Description, &b.AssetID, &b.ThumbnailAssetID, &b.IsActive, &b.CreatedAt)
	b.ResolveURLs()
	return b, err
}

func (r *BackdropRepository) List(ctx context.Context, f ListFilter) ([]models.Backdrop, error) {
	q := backdropSelect + " WHERE 1 = 1"
	var args []any
	if f.ActiveOnly {
		q += " AND b.is_active = 1"
	}
	if f.Category != "" {
		q += " AND c.slug = ?"
		args = append(args, f.Category)
	}
	if f.Query != "" {
		q += " AND b.title LIKE ?"
		args = append(args, "%"+f.Query+"%")
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY b.created_at DESC, b.id DESC LIMIT 500", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Backdrop{}
	for rows.Next() {
		b, err := scanBackdrop(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *BackdropRepository) Get(ctx context.Context, id uint64) (models.Backdrop, error) {
	b, err := scanBackdrop(r.db.QueryRowContext(ctx, backdropSelect+" WHERE b.id = ?", id))
	return b, mapErr(err)
}

func (r *BackdropRepository) Create(ctx context.Context, in models.BackdropInput, assetID uint64, thumbID *uint64, active bool) (uint64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO backdrops (category_id, title, description, asset_id, thumbnail_asset_id, is_active) VALUES (?, ?, NULLIF(?, ''), ?, ?, ?)",
		in.CategoryID, in.Title, in.Description, assetID, thumbID, active)
	if err != nil {
		return 0, mapErr(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *BackdropRepository) Update(ctx context.Context, id uint64, in models.BackdropInput, active bool) error {
	return affected(r.db.ExecContext(ctx,
		"UPDATE backdrops SET category_id = ?, title = ?, description = NULLIF(?, ''), is_active = ? WHERE id = ?",
		in.CategoryID, in.Title, in.Description, active, id))
}

func (r *BackdropRepository) Delete(ctx context.Context, id uint64) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM backdrops WHERE id = ?", id))
}
