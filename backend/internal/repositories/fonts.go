package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type FontRepository struct{ db *sql.DB }

func NewFontRepository(db *sql.DB) *FontRepository { return &FontRepository{db: db} }

func scanFont(s rowScanner) (models.Font, error) {
	var f models.Font
	err := s.Scan(&f.ID, &f.Family, &f.Category, &f.AssetID, &f.IsActive)
	f.FileURL = models.AssetURL(f.AssetID)
	return f, err
}

func (r *FontRepository) List(ctx context.Context, activeOnly bool) ([]models.Font, error) {
	q := "SELECT id, family, category, asset_id, is_active FROM fonts"
	if activeOnly {
		q += " WHERE is_active = 1"
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY family")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Font{}
	for rows.Next() {
		f, err := scanFont(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *FontRepository) Get(ctx context.Context, id uint64) (models.Font, error) {
	f, err := scanFont(r.db.QueryRowContext(ctx, "SELECT id, family, category, asset_id, is_active FROM fonts WHERE id = ?", id))
	return f, mapErr(err)
}

func (r *FontRepository) Create(ctx context.Context, in models.FontInput, assetID uint64, active bool) (uint64, error) {
	res, err := r.db.ExecContext(ctx, "INSERT INTO fonts (family, category, asset_id, is_active) VALUES (?, ?, ?, ?)",
		in.Family, in.Category, assetID, active)
	if err != nil {
		return 0, mapErr(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *FontRepository) Update(ctx context.Context, id uint64, in models.FontInput, active bool) error {
	return affected(r.db.ExecContext(ctx, "UPDATE fonts SET family = ?, category = ?, is_active = ? WHERE id = ?",
		in.Family, in.Category, active, id))
}

func (r *FontRepository) Delete(ctx context.Context, id uint64) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM fonts WHERE id = ?", id))
}
