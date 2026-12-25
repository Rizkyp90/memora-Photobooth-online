package repositories

import (
	"context"
	"database/sql"

	"memora/backend/internal/models"
)

type TemplateRepository struct {
	db     *sql.DB
	frames *FrameRepository
}

func NewTemplateRepository(db *sql.DB, frames *FrameRepository) *TemplateRepository {
	return &TemplateRepository{db: db, frames: frames}
}

const templateSelect = `SELECT t.id, t.slug, t.title, t.category_id, c.name, t.frame_id, t.backdrop_id, t.default_font_id,
	t.mode, t.is_published, t.uses_count, bd.asset_id
	FROM templates t
	LEFT JOIN categories c ON c.id = t.category_id
	LEFT JOIN backdrops bd ON bd.id = t.backdrop_id`

func scanTemplate(s rowScanner) (models.Template, error) {
	var t models.Template
	var backdropAsset *uint64
	err := s.Scan(&t.ID, &t.Slug, &t.Title, &t.CategoryID, &t.CategoryName, &t.FrameID, &t.BackdropID, &t.DefaultFontID,
		&t.Mode, &t.IsPublished, &t.UsesCount, &backdropAsset)
	t.BackdropURL = models.OptAssetURL(backdropAsset)
	t.Elements = []models.TemplateElement{}
	return t, err
}

func (r *TemplateRepository) List(ctx context.Context, publishedOnly bool, category string) ([]models.Template, error) {
	q := templateSelect + " WHERE 1 = 1"
	var args []any
	if publishedOnly {
		q += " AND t.is_published = 1"
	}
	if category != "" {
		q += " AND c.slug = ?"
		args = append(args, category)
	}
	rows, err := r.db.QueryContext(ctx, q+" ORDER BY t.uses_count DESC, t.id DESC LIMIT 200", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Template{}
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, r.hydrate(ctx, out)
}

func (r *TemplateRepository) GetBySlug(ctx context.Context, slug string, publishedOnly bool) (models.Template, error) {
	q := templateSelect + " WHERE t.slug = ?"
	if publishedOnly {
		q += " AND t.is_published = 1"
	}
	t, err := scanTemplate(r.db.QueryRowContext(ctx, q, slug))
	if err != nil {
		return t, mapErr(err)
	}
	list := []models.Template{t}
	if err := r.hydrate(ctx, list); err != nil {
		return t, err
	}
	return list[0], nil
}

func (r *TemplateRepository) hydrate(ctx context.Context, ts []models.Template) error {
	if len(ts) == 0 {
		return nil
	}
	var frameIDs []uint64
	idx := map[uint64]int{}
	args := make([]any, len(ts))
	for i, t := range ts {
		idx[t.ID] = i
		args[i] = t.ID
		if t.FrameID != nil {
			frameIDs = append(frameIDs, *t.FrameID)
		}
	}
	frames, err := r.frames.GetMany(ctx, frameIDs)
	if err != nil {
		return err
	}
	for i := range ts {
		if ts[i].FrameID != nil {
			if f, ok := frames[*ts[i].FrameID]; ok {
				fc := f
				ts[i].Frame = &fc
			}
		}
	}
	rows, err := r.db.QueryContext(ctx, `SELECT te.template_id, te.sticker_id, st.asset_id, te.props, te.z_index
		FROM template_elements te JOIN stickers st ON st.id = te.sticker_id
		WHERE te.template_id IN (`+placeholders(len(ts))+`) ORDER BY te.z_index, te.id`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var tid, assetID uint64
		var e models.TemplateElement
		var props []byte
		if err := rows.Scan(&tid, &e.StickerID, &assetID, &props, &e.ZIndex); err != nil {
			return err
		}
		e.Props = props
		e.StickerURL = models.AssetURL(assetID)
		i := idx[tid]
		ts[i].Elements = append(ts[i].Elements, e)
	}
	return rows.Err()
}

func insertElements(ctx context.Context, tx *sql.Tx, templateID uint64, els []models.TemplateElementInput) error {
	for _, e := range els {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO template_elements (template_id, element_type, sticker_id, props, z_index) VALUES (?, 'sticker', ?, ?, ?)",
			templateID, e.StickerID, string(e.Props), e.ZIndex); err != nil {
			return err
		}
	}
	return nil
}

func (r *TemplateRepository) Create(ctx context.Context, slug string, in models.TemplateInput) (uint64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx,
		"INSERT INTO templates (slug, title, category_id, frame_id, backdrop_id, default_font_id, mode, is_published) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		slug, in.Title, in.CategoryID, in.FrameID, in.BackdropID, in.DefaultFontID, in.Mode, in.IsPublished)
	if err != nil {
		return 0, mapErr(err)
	}
	lid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := insertElements(ctx, tx, uint64(lid), in.Elements); err != nil {
		return 0, mapErr(err)
	}
	return uint64(lid), tx.Commit()
}

func (r *TemplateRepository) Update(ctx context.Context, id uint64, in models.TemplateInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := affected(tx.ExecContext(ctx,
		"UPDATE templates SET title = ?, category_id = ?, frame_id = ?, backdrop_id = ?, default_font_id = ?, mode = ?, is_published = ? WHERE id = ?",
		in.Title, in.CategoryID, in.FrameID, in.BackdropID, in.DefaultFontID, in.Mode, in.IsPublished, id)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM template_elements WHERE template_id = ?", id); err != nil {
		return err
	}
	if err := insertElements(ctx, tx, id, in.Elements); err != nil {
		return mapErr(err)
	}
	return tx.Commit()
}

func (r *TemplateRepository) Delete(ctx context.Context, id uint64) error {
	return affected(r.db.ExecContext(ctx, "DELETE FROM templates WHERE id = ?", id))
}

func (r *TemplateRepository) GetByID(ctx context.Context, id uint64) (models.Template, error) {
	t, err := scanTemplate(r.db.QueryRowContext(ctx, templateSelect+" WHERE t.id = ?", id))
	if err != nil {
		return t, mapErr(err)
	}
	list := []models.Template{t}
	if err := r.hydrate(ctx, list); err != nil {
		return t, err
	}
	return list[0], nil
}
