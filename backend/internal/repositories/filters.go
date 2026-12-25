package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type FilterRepository struct{ db *sql.DB }

func NewFilterRepository(db *sql.DB) *FilterRepository { return &FilterRepository{db: db} }

const filterSelect = "SELECT id, slug, title, params, default_intensity, sort_order, is_active FROM filters"

func scanFilter(s rowScanner) (models.Filter, error) {
	var f models.Filter
	var params []byte
	err := s.Scan(&f.ID, &f.Slug, &f.Title, &params, &f.DefaultIntensity, &f.SortOrder, &f.IsActive)
	f.Params = params
	return f, err
}

func (r *FilterRepository) List(ctx context.Context, activeOnly bool) ([]models.Filter, error) {
	q := filterSelect
	if activeOnly {
		q += " WHERE is_active = 1"
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY sort_order, title")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Filter{}
	for rows.Next() {
		f, err := scanFilter(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *FilterRepository) Get(ctx context.Context, id uint64) (models.Filter, error) {
	f, err := scanFilter(r.db.QueryRowContext(ctx, filterSelect+" WHERE id = ?", id))
	return f, mapErr(err)
}

func (r *FilterRepository) Create(ctx context.Context, slug string, in models.FilterInput, active bool) (uint64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO filters (slug, title, params, default_intensity, sort_order, is_active) VALUES (?, ?, ?, ?, ?, ?)",
		slug, in.Title, string(in.Params), in.DefaultIntensity, in.SortOrder, active)
	if err != nil {
		return 0, mapErr(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *FilterRepository) Update(ctx context.Context, id uint64, in models.FilterInput, active bool) error {
	return affected(r.db.ExecContext(ctx,
		"UPDATE filters SET title = ?, params = ?, default_intensity = ?, sort_order = ?, is_active = ? WHERE id = ?",
		in.Title, string(in.Params), in.DefaultIntensity, in.SortOrder, active, id))
}

func (r *FilterRepository) Delete(ctx context.Context, id uint64) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM filters WHERE id = ?", id))
}
