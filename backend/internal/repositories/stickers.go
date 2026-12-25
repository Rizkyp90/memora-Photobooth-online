package repositories

import (
	"context"
	"database/sql"
	"encoding/json"

	"memora/backend/internal/models"
)

type StickerRepository struct{ db *sql.DB }

func NewStickerRepository(db *sql.DB) *StickerRepository { return &StickerRepository{db: db} }

const stickerSelect = `SELECT s.id, s.category_id, c.name, s.title, s.tags, s.asset_id, s.is_active
	FROM stickers s LEFT JOIN categories c ON c.id = s.category_id`

func scanSticker(sc rowScanner) (models.Sticker, error) {
	var s models.Sticker
	var tags []byte
	err := sc.Scan(&s.ID, &s.CategoryID, &s.CategoryName, &s.Title, &tags, &s.AssetID, &s.IsActive)
	s.Tags = []string{}
	if len(tags) > 0 {
		_ = json.Unmarshal(tags, &s.Tags)
	}
	s.ImageURL = models.AssetURL(s.AssetID)
	return s, err
}

func (r *StickerRepository) List(ctx context.Context, f ListFilter) ([]models.Sticker, error) {
	q := stickerSelect + " WHERE 1 = 1"
	var args []any
	if f.ActiveOnly {
		q += " AND s.is_active = 1"
	}
	if f.Category != "" {
		q += " AND c.slug = ?"
		args = append(args, f.Category)
	}
	if f.Query != "" {
		q += " AND (s.title LIKE ? OR CAST(s.tags AS CHAR) LIKE ?)"
		args = append(args, "%"+f.Query+"%", "%"+f.Query+"%")
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY s.id DESC LIMIT 1000", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Sticker{}
	for rows.Next() {
		s, err := scanSticker(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *StickerRepository) Get(ctx context.Context, id uint64) (models.Sticker, error) {
	s, err := scanSticker(r.db.QueryRowContext(ctx, stickerSelect+" WHERE s.id = ?", id))
	return s, mapErr(err)
}

func (r *StickerRepository) Create(ctx context.Context, in models.StickerInput, assetID uint64, active bool) (uint64, error) {
	tags, _ := json.Marshal(in.Tags)
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO stickers (category_id, title, tags, asset_id, is_active) VALUES (?, ?, ?, ?, ?)",
		in.CategoryID, in.Title, string(tags), assetID, active)
	if err != nil {
		return 0, mapErr(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *StickerRepository) Update(ctx context.Context, id uint64, in models.StickerInput, active bool) error {
	tags, _ := json.Marshal(in.Tags)
	return affected(r.db.ExecContext(ctx,
		"UPDATE stickers SET category_id = ?, title = ?, tags = ?, is_active = ? WHERE id = ?",
		in.CategoryID, in.Title, string(tags), active, id))
}

func (r *StickerRepository) Delete(ctx context.Context, id uint64) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM stickers WHERE id = ?", id))
}
