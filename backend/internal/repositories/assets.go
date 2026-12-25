package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type AssetRepository struct{ db *sql.DB }

func NewAssetRepository(db *sql.DB) *AssetRepository { return &AssetRepository{db: db} }

func (r *AssetRepository) Insert(ctx context.Context, a models.Asset) (uint64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO assets (kind, storage_key, mime_type, size_bytes, width, height, sha256) VALUES (?, ?, ?, ?, ?, ?, ?)",
		a.Kind, a.StorageKey, a.MimeType, a.SizeBytes, a.Width, a.Height, a.SHA256)
	if err != nil {
		return 0, mapErr(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *AssetRepository) Get(ctx context.Context, id uint64) (models.Asset, error) {
	var a models.Asset
	err := r.db.QueryRowContext(ctx,
		"SELECT id, kind, storage_key, mime_type, size_bytes, width, height, sha256 FROM assets WHERE id = ?", id).
		Scan(&a.ID, &a.Kind, &a.StorageKey, &a.MimeType, &a.SizeBytes, &a.Width, &a.Height, &a.SHA256)
	return a, mapErr(err)
}

func (r *AssetRepository) Delete(ctx context.Context, id uint64) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM assets WHERE id = ?", id))
}
