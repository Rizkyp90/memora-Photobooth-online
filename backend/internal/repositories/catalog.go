package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type CatalogRepository struct{ db *sql.DB }

func NewCatalogRepository(db *sql.DB) *CatalogRepository { return &CatalogRepository{db: db} }

// Overview returns the headline numbers for the admin dashboard.
func (r *CatalogRepository) Overview(ctx context.Context) (models.AdminOverview, error) {
	var o models.AdminOverview
	err := r.db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM photo_sessions WHERE expires_at > UTC_TIMESTAMP(3)),
		(SELECT COUNT(*) FROM photo_sessions),
		(SELECT COUNT(*) FROM photobooth_rooms WHERE status IN ('waiting','capturing','composing') AND expires_at > UTC_TIMESTAMP(3)),
		(SELECT COUNT(*) FROM photobooth_rooms),
		(SELECT COUNT(*) FROM assets),
		(SELECT COUNT(*) FROM templates WHERE is_published = 1),
		(SELECT COALESCE(SUM(size_bytes), 0) FROM photos),
		(SELECT COALESCE(SUM(size_bytes), 0) FROM assets),
		(SELECT COUNT(*) FROM photo_sessions WHERE expires_at <= UTC_TIMESTAMP(3))`).Scan(
		&o.ActiveSessions, &o.TotalSessions, &o.ActiveRooms, &o.TotalRooms, &o.TotalAssets,
		&o.PublishedTemplates, &o.UserStorageBytes, &o.AssetStorageBytes, &o.ExpiredSessions)
	o.RecentSessions = []models.AdminSession{}
	o.PopularTemplates = []models.PopularTemplate{}
	return o, err
}

func (r *CatalogRepository) Ping(ctx context.Context) error { return r.db.PingContext(ctx) }
