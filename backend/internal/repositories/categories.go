package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type CategoryRepository struct{ db *sql.DB }

func NewCategoryRepository(db *sql.DB) *CategoryRepository { return &CategoryRepository{db: db} }

func (r *CategoryRepository) List(ctx context.Context, kind string, activeOnly bool) ([]models.Category, error) {
	q := "SELECT id, kind, slug, name, sort_order, is_active FROM categories WHERE kind = ?"
	if activeOnly {
		q += " AND is_active = 1"
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY sort_order, name", kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Category{}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Kind, &c.Slug, &c.Name, &c.SortOrder, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CategoryRepository) Create(ctx context.Context, kind, slug, name string, sortOrder int, active bool) (uint64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO categories (kind, slug, name, sort_order, is_active) VALUES (?, ?, ?, ?, ?)", kind, slug, name, sortOrder, active)
	if err != nil {
		return 0, mapErr(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *CategoryRepository) Update(ctx context.Context, id uint64, name string, sortOrder int, active bool) error {
	return affected(r.db.ExecContext(ctx, "UPDATE categories SET name = ?, sort_order = ?, is_active = ? WHERE id = ?", name, sortOrder, active, id))
}

func (r *CategoryRepository) Delete(ctx context.Context, id uint64) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM categories WHERE id = ?", id))
}
