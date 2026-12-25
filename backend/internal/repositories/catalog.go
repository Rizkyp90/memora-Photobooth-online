package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type CatalogRepository struct{ db *sql.DB }

func NewCatalogRepository(db *sql.DB) *CatalogRepository { return &CatalogRepository{db: db} }

func (r *CatalogRepository) Overview(ctx context.Context) (models.Overview, error) {
	var o models.Overview
	err := r.db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM photo_sessions WHERE expires_at > UTC_TIMESTAMP(3)),
		(SELECT COUNT(*) FROM photobooth_rooms WHERE status IN ('waiting','capturing','composing') AND expires_at > UTC_TIMESTAMP(3)),
		(SELECT COUNT(*) FROM assets),
		(SELECT COUNT(*) FROM templates WHERE is_published = 1),
		(SELECT COALESCE(SUM(size_bytes), 0) FROM photos),
		(SELECT COALESCE(SUM(size_bytes), 0) FROM assets)`).Scan(
		&o.ActiveSessions, &o.ActiveRooms, &o.TotalAssets, &o.PublishedTemplates, &o.UserStorageBytes, &o.AssetStorageBytes)
	return o, err
}

func (r *CatalogRepository) Ping(ctx context.Context) error { return r.db.PingContext(ctx) }
