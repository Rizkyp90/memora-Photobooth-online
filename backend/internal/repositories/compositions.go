package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
)

type CompositionRepository struct{ db *sql.DB }

func NewCompositionRepository(db *sql.DB) *CompositionRepository {
	return &CompositionRepository{db: db}
}

func (r *CompositionRepository) Get(ctx context.Context, sessionID string) (models.Composition, error) {
	var c models.Composition
	var doc []byte
	err := r.db.QueryRowContext(ctx,
		"SELECT id, mode, canvas_width, canvas_height, canvas_json, version, export_key IS NOT NULL, updated_at FROM compositions WHERE session_id = ?", sessionID).
		Scan(&c.ID, &c.Mode, &c.CanvasWidth, &c.CanvasHeight, &doc, &c.Version, &c.HasExport, &c.UpdatedAt)
	c.Document = doc
	return c, mapErr(err)
}

// Save creates the composition when baseVersion is 0, otherwise updates it only
// if nobody saved a newer version meanwhile. A stale write returns ErrConflict.
func (r *CompositionRepository) Save(ctx context.Context, sessionID, newID string, in models.CompositionInput, w, h int, templateID *uint64) (int, error) {
	if in.BaseVersion == 0 {
		_, err := r.db.ExecContext(ctx,
			"INSERT INTO compositions (id, session_id, template_id, mode, canvas_width, canvas_height, canvas_json, version) VALUES (?, ?, ?, ?, ?, ?, ?, 1)",
			newID, sessionID, templateID, in.Mode, w, h, string(in.Document))
		if err != nil {
			return 0, mapErr(err)
		}
		return 1, nil
	}
	res, err := r.db.ExecContext(ctx,
		"UPDATE compositions SET template_id = ?, mode = ?, canvas_width = ?, canvas_height = ?, canvas_json = ?, version = version + 1 WHERE session_id = ? AND version = ?",
		templateID, in.Mode, w, h, string(in.Document), sessionID, in.BaseVersion)
	if err != nil {
		return 0, mapErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, apperr.ErrConflict
	}
	return in.BaseVersion + 1, nil
}

// ExportKeys returns the stored export and preview keys, which may be empty.
func (r *CompositionRepository) ExportKeys(ctx context.Context, sessionID string) (export, preview *string, err error) {
	err = r.db.QueryRowContext(ctx, "SELECT export_key, preview_key FROM compositions WHERE session_id = ?", sessionID).Scan(&export, &preview)
	return export, preview, mapErr(err)
}

func (r *CompositionRepository) SetExport(ctx context.Context, sessionID, exportKey, previewKey string) error {
	return affected(r.db.ExecContext(ctx, "UPDATE compositions SET export_key = ?, preview_key = ? WHERE session_id = ?", exportKey, previewKey, sessionID))
}
