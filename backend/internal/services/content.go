package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
)

// ContentService manages the admin curated catalog: categories, backdrops,
// stickers, fonts, filters, frames and templates.
type ContentService struct {
	Categories *repositories.CategoryRepository
	Backdrops  *repositories.BackdropRepository
	Stickers   *repositories.StickerRepository
	Fonts      *repositories.FontRepository
	Filters    *repositories.FilterRepository
	Frames     *repositories.FrameRepository
	Templates  *repositories.TemplateRepository
	Audit      *repositories.AuditRepository
	Assets     *AssetService
}

var (
	nonSlug     = regexp.MustCompile(`[^a-z0-9]+`)
	hexColor    = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	ratioFormat = regexp.MustCompile(`^[0-9]{1,2}:[0-9]{1,2}$`)

	categoryKinds  = map[string]bool{"template": true, "backdrop": true, "sticker": true, "font": true, "frame": true}
	templateModes  = map[string]bool{"strip": true, "polaroid": true, "custom": true}
	fontCategories = map[string]bool{"rounded": true, "handwritten": true, "sans": true, "serif": true, "display": true}
)

func slugify(s string) string {
	s = strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if s == "" {
		s = "item"
	}
	if len(s) > 60 {
		s = strings.Trim(s[:60], "-")
	}
	return s
}

// insertUnique retries with a random suffix when the slug is already taken.
func insertUnique(base string, try func(slug string) error) error {
	slug := base
	for i := 0; i < 4; i++ {
		err := try(slug)
		if !errors.Is(err, apperr.ErrConflict) {
			return err
		}
		slug = base + "-" + randHex(2)
	}
	return apperr.ErrConflict
}

func text(field, v string, max int) (string, error) {
	v = strings.TrimSpace(v)
	if n := utf8.RuneCountInString(v); n < 1 || n > max {
		return "", apperr.Invalid(fmt.Sprintf("%s must be between 1 and %d characters.", field, max))
	}
	return v, nil
}

func optionalText(field, v string, max int) (string, error) {
	v = strings.TrimSpace(v)
	if utf8.RuneCountInString(v) > max {
		return "", apperr.Invalid(fmt.Sprintf("%s can be at most %d characters.", field, max))
	}
	return v, nil
}

// cleanLine is optionalText for a single line of visitor text: control
// characters become spaces and runs of space collapse.
func cleanLine(field, v string, max int) (string, error) {
	v = strings.Join(strings.FieldsFunc(v, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	return optionalText(field, v, max)
}

func flag(p *bool, fallback bool) bool {
	if p == nil {
		return fallback
	}
	return *p
}

// Record writes an admin action made outside the content service to the audit log.
func (s *ContentService) Record(ctx context.Context, action, target string) {
	s.audit(ctx, action, target)
}

func (s *ContentService) audit(ctx context.Context, action, target string) {
	if err := s.Audit.Log(ctx, action, target); err != nil {
		slog.Warn("audit log failed", "action", action, "error", err)
	}
}

// ---- categories

func (s *ContentService) ListCategories(ctx context.Context, kind string, activeOnly bool) ([]models.Category, error) {
	if !categoryKinds[kind] {
		return nil, apperr.Invalid("Choose a valid category type.")
	}
	return s.Categories.List(ctx, kind, activeOnly)
}

func (s *ContentService) CreateCategory(ctx context.Context, in models.CategoryInput) (models.Category, error) {
	if !categoryKinds[in.Kind] {
		return models.Category{}, apperr.Invalid("Choose a valid category type.")
	}
	name, err := text("Name", in.Name, 80)
	if err != nil {
		return models.Category{}, err
	}
	c := models.Category{Kind: in.Kind, Name: name, SortOrder: in.SortOrder, IsActive: flag(in.IsActive, true)}
	err = insertUnique(slugify(name), func(slug string) error {
		id, err := s.Categories.Create(ctx, c.Kind, slug, c.Name, c.SortOrder, c.IsActive)
		c.ID, c.Slug = id, slug
		return err
	})
	if err == nil {
		s.audit(ctx, "category.create", c.Kind+"/"+c.Slug)
	}
	return c, err
}

func (s *ContentService) UpdateCategory(ctx context.Context, id uint64, in models.CategoryInput) error {
	name, err := text("Name", in.Name, 80)
	if err != nil {
		return err
	}
	return s.Categories.Update(ctx, id, name, in.SortOrder, flag(in.IsActive, true))
}

func (s *ContentService) DeleteCategory(ctx context.Context, id uint64) error {
	if err := s.Categories.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "category.delete", fmt.Sprint(id))
	return nil
}

// ---- backdrops

func validBackdrop(in models.BackdropInput) (models.BackdropInput, error) {
	var err error
	if in.Title, err = text("Title", in.Title, 120); err != nil {
		return in, err
	}
	in.Description, err = optionalText("Description", in.Description, 500)
	return in, err
}

func (s *ContentService) ListBackdrops(ctx context.Context, f repositories.ListFilter) ([]models.Backdrop, error) {
	return s.Backdrops.List(ctx, f)
}

func (s *ContentService) CreateBackdrop(ctx context.Context, in models.BackdropInput, data []byte) (models.Backdrop, error) {
	in, err := validBackdrop(in)
	if err != nil {
		return models.Backdrop{}, err
	}
	asset, thumb, err := s.Assets.Save(ctx, "backdrop", data)
	if err != nil {
		return models.Backdrop{}, err
	}
	var thumbID *uint64
	ids := []uint64{asset.ID}
	if thumb != nil {
		thumbID = &thumb.ID
		ids = append(ids, thumb.ID)
	}
	id, err := s.Backdrops.Create(ctx, in, asset.ID, thumbID, flag(in.IsActive, true))
	if err != nil {
		s.Assets.Remove(ctx, ids...)
		return models.Backdrop{}, err
	}
	s.audit(ctx, "backdrop.create", fmt.Sprint(id))
	return s.Backdrops.Get(ctx, id)
}

func (s *ContentService) UpdateBackdrop(ctx context.Context, id uint64, in models.BackdropInput) (models.Backdrop, error) {
	in, err := validBackdrop(in)
	if err != nil {
		return models.Backdrop{}, err
	}
	if err := s.Backdrops.Update(ctx, id, in, flag(in.IsActive, true)); err != nil {
		return models.Backdrop{}, err
	}
	return s.Backdrops.Get(ctx, id)
}

func (s *ContentService) DeleteBackdrop(ctx context.Context, id uint64) error {
	b, err := s.Backdrops.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.Backdrops.Delete(ctx, id); err != nil {
		return err
	}
	ids := []uint64{b.AssetID}
	if b.ThumbnailAssetID != nil {
		ids = append(ids, *b.ThumbnailAssetID)
	}
	s.Assets.Remove(ctx, ids...)
	s.audit(ctx, "backdrop.delete", fmt.Sprint(id))
	return nil
}

// ---- stickers

func validSticker(in models.StickerInput) (models.StickerInput, error) {
	var err error
	if in.Title, err = text("Title", in.Title, 120); err != nil {
		return in, err
	}
	seen := map[string]bool{}
	tags := []string{}
	for _, t := range in.Tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		if utf8.RuneCountInString(t) > 30 {
			return in, apperr.Invalid("Each tag can be at most 30 characters.")
		}
		seen[t] = true
		tags = append(tags, t)
	}
	if len(tags) > 10 {
		return in, apperr.Invalid("Use at most 10 tags.")
	}
	in.Tags = tags
	return in, nil
}

func (s *ContentService) ListStickers(ctx context.Context, f repositories.ListFilter) ([]models.Sticker, error) {
	return s.Stickers.List(ctx, f)
}

func (s *ContentService) CreateSticker(ctx context.Context, in models.StickerInput, data []byte) (models.Sticker, error) {
	in, err := validSticker(in)
	if err != nil {
		return models.Sticker{}, err
	}
	asset, _, err := s.Assets.Save(ctx, "sticker", data)
	if err != nil {
		return models.Sticker{}, err
	}
	id, err := s.Stickers.Create(ctx, in, asset.ID, flag(in.IsActive, true))
	if err != nil {
		s.Assets.Remove(ctx, asset.ID)
		return models.Sticker{}, err
	}
	s.audit(ctx, "sticker.create", fmt.Sprint(id))
	return s.Stickers.Get(ctx, id)
}

func (s *ContentService) UpdateSticker(ctx context.Context, id uint64, in models.StickerInput) (models.Sticker, error) {
	in, err := validSticker(in)
	if err != nil {
		return models.Sticker{}, err
	}
	if err := s.Stickers.Update(ctx, id, in, flag(in.IsActive, true)); err != nil {
		return models.Sticker{}, err
	}
	return s.Stickers.Get(ctx, id)
}

func (s *ContentService) DeleteSticker(ctx context.Context, id uint64) error {
	st, err := s.Stickers.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.Stickers.Delete(ctx, id); err != nil {
		return err
	}
	s.Assets.Remove(ctx, st.AssetID)
	s.audit(ctx, "sticker.delete", fmt.Sprint(id))
	return nil
}

// ---- fonts

func validFont(in models.FontInput) (models.FontInput, error) {
	var err error
	if in.Family, err = text("Font name", in.Family, 80); err != nil {
		return in, err
	}
	if in.Category == "" {
		in.Category = "sans"
	}
	if !fontCategories[in.Category] {
		return in, apperr.Invalid("Choose a valid font category.")
	}
	return in, nil
}

func (s *ContentService) ListFonts(ctx context.Context, activeOnly bool) ([]models.Font, error) {
	return s.Fonts.List(ctx, activeOnly)
}

func (s *ContentService) CreateFont(ctx context.Context, in models.FontInput, data []byte) (models.Font, error) {
	in, err := validFont(in)
	if err != nil {
		return models.Font{}, err
	}
	asset, _, err := s.Assets.Save(ctx, "font", data)
	if err != nil {
		return models.Font{}, err
	}
	id, err := s.Fonts.Create(ctx, in, asset.ID, flag(in.IsActive, true))
	if err != nil {
		s.Assets.Remove(ctx, asset.ID)
		return models.Font{}, err
	}
	s.audit(ctx, "font.create", fmt.Sprint(id))
	return s.Fonts.Get(ctx, id)
}

func (s *ContentService) UpdateFont(ctx context.Context, id uint64, in models.FontInput) (models.Font, error) {
	in, err := validFont(in)
	if err != nil {
		return models.Font{}, err
	}
	if err := s.Fonts.Update(ctx, id, in, flag(in.IsActive, true)); err != nil {
		return models.Font{}, err
	}
	return s.Fonts.Get(ctx, id)
}

func (s *ContentService) DeleteFont(ctx context.Context, id uint64) error {
	f, err := s.Fonts.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.Fonts.Delete(ctx, id); err != nil {
		return err
	}
	s.Assets.Remove(ctx, f.AssetID)
	s.audit(ctx, "font.delete", fmt.Sprint(id))
	return nil
}

// ---- filters

func validFilter(in models.FilterInput) (models.FilterInput, error) {
	var err error
	if in.Title, err = text("Name", in.Title, 80); err != nil {
		return in, err
	}
	if in.DefaultIntensity < 0 || in.DefaultIntensity > 100 {
		return in, apperr.Invalid("Default intensity must be between 0 and 100.")
	}
	var obj map[string]any
	if len(in.Params) == 0 || len(in.Params) > 2000 || json.Unmarshal(in.Params, &obj) != nil || obj == nil {
		return in, apperr.Invalid("Settings must be a JSON object of at most 2000 characters.")
	}
	return in, nil
}

func (s *ContentService) ListFilters(ctx context.Context, activeOnly bool) ([]models.Filter, error) {
	return s.Filters.List(ctx, activeOnly)
}

func (s *ContentService) CreateFilter(ctx context.Context, in models.FilterInput) (models.Filter, error) {
	in, err := validFilter(in)
	if err != nil {
		return models.Filter{}, err
	}
	var id uint64
	err = insertUnique(slugify(in.Title), func(slug string) error {
		var e error
		id, e = s.Filters.Create(ctx, slug, in, flag(in.IsActive, true))
		return e
	})
	if err != nil {
		return models.Filter{}, err
	}
	s.audit(ctx, "filter.create", fmt.Sprint(id))
	return s.Filters.Get(ctx, id)
}

func (s *ContentService) UpdateFilter(ctx context.Context, id uint64, in models.FilterInput) (models.Filter, error) {
	in, err := validFilter(in)
	if err != nil {
		return models.Filter{}, err
	}
	if err := s.Filters.Update(ctx, id, in, flag(in.IsActive, true)); err != nil {
		return models.Filter{}, err
	}
	return s.Filters.Get(ctx, id)
}

func (s *ContentService) DeleteFilter(ctx context.Context, id uint64) error {
	if err := s.Filters.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "filter.delete", fmt.Sprint(id))
	return nil
}

// ---- frames

func validFrame(in models.FrameInput) (models.FrameInput, error) {
	var err error
	if in.Title, err = text("Title", in.Title, 120); err != nil {
		return in, err
	}
	if in.CanvasWidth < 200 || in.CanvasWidth > 4000 || in.CanvasHeight < 200 || in.CanvasHeight > 6000 {
		return in, apperr.Invalid("Canvas width must be 200 to 4000 and height 200 to 6000.")
	}
	if in.BorderWidth < 0 || in.BorderWidth > 200 || in.SlotSpacing < 0 || in.SlotSpacing > 200 {
		return in, apperr.Invalid("Border and spacing must be between 0 and 200.")
	}
	if !hexColor.MatchString(in.BackgroundColor) {
		return in, apperr.Invalid("Background color must look like #FFFFFF.")
	}
	if len(in.Slots) < 1 || len(in.Slots) > 12 {
		return in, apperr.Invalid("A frame needs between 1 and 12 photo slots.")
	}
	for i, sl := range in.Slots {
		if sl.Width < 20 || sl.Height < 20 || sl.X < 0 || sl.Y < 0 || sl.X+sl.Width > in.CanvasWidth || sl.Y+sl.Height > in.CanvasHeight {
			return in, apperr.Invalid(fmt.Sprintf("Photo slot %d must stay inside the canvas and be at least 20 by 20.", i+1))
		}
		if sl.Rotation < -45 || sl.Rotation > 45 {
			return in, apperr.Invalid(fmt.Sprintf("Photo slot %d rotation must be between -45 and 45 degrees.", i+1))
		}
		if !ratioFormat.MatchString(sl.AspectRatio) {
			in.Slots[i].AspectRatio = "4:3"
		}
	}
	return in, nil
}

func (s *ContentService) ListFrames(ctx context.Context, activeOnly bool) ([]models.Frame, error) {
	return s.Frames.List(ctx, activeOnly)
}

func (s *ContentService) CreateFrame(ctx context.Context, in models.FrameInput) (models.Frame, error) {
	in, err := validFrame(in)
	if err != nil {
		return models.Frame{}, err
	}
	var id uint64
	err = insertUnique(slugify(in.Title), func(slug string) error {
		var e error
		id, e = s.Frames.Create(ctx, slug, in, flag(in.IsActive, true))
		return e
	})
	if err != nil {
		return models.Frame{}, err
	}
	s.audit(ctx, "frame.create", fmt.Sprint(id))
	return s.Frames.Get(ctx, id)
}

func (s *ContentService) UpdateFrame(ctx context.Context, id uint64, in models.FrameInput) (models.Frame, error) {
	in, err := validFrame(in)
	if err != nil {
		return models.Frame{}, err
	}
	if err := s.Frames.Update(ctx, id, in, flag(in.IsActive, true)); err != nil {
		return models.Frame{}, err
	}
	return s.Frames.Get(ctx, id)
}

func (s *ContentService) DeleteFrame(ctx context.Context, id uint64) error {
	if err := s.Frames.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "frame.delete", fmt.Sprint(id))
	return nil
}

// ---- templates

func validTemplate(in models.TemplateInput) (models.TemplateInput, error) {
	var err error
	if in.Title, err = text("Title", in.Title, 120); err != nil {
		return in, err
	}
	if !templateModes[in.Mode] {
		return in, apperr.Invalid("Choose strip, polaroid or custom.")
	}
	if in.IsPublished && in.FrameID == nil {
		return in, apperr.Invalid("Choose a frame before publishing this template.")
	}
	if len(in.Elements) > 30 {
		return in, apperr.Invalid("A template can have at most 30 decorative stickers.")
	}
	for i, e := range in.Elements {
		var obj map[string]any
		if len(e.Props) == 0 {
			in.Elements[i].Props = json.RawMessage(`{}`)
		} else if len(e.Props) > 1000 || json.Unmarshal(e.Props, &obj) != nil || obj == nil {
			return in, apperr.Invalid("Sticker placement must be a small JSON object.")
		}
		if e.StickerID == 0 {
			return in, apperr.Invalid("Each decorative sticker needs a sticker.")
		}
	}
	return in, nil
}

func (s *ContentService) ListTemplates(ctx context.Context, publishedOnly bool, category string) ([]models.Template, error) {
	return s.Templates.List(ctx, publishedOnly, category)
}

func (s *ContentService) TemplateBySlug(ctx context.Context, slug string, publishedOnly bool) (models.Template, error) {
	return s.Templates.GetBySlug(ctx, slug, publishedOnly)
}

func (s *ContentService) CreateTemplate(ctx context.Context, in models.TemplateInput) (models.Template, error) {
	in, err := validTemplate(in)
	if err != nil {
		return models.Template{}, err
	}
	var id uint64
	err = insertUnique(slugify(in.Title), func(slug string) error {
		var e error
		id, e = s.Templates.Create(ctx, slug, in)
		return e
	})
	if err != nil {
		return models.Template{}, err
	}
	s.audit(ctx, "template.create", fmt.Sprint(id))
	return s.Templates.GetByID(ctx, id)
}

func (s *ContentService) UpdateTemplate(ctx context.Context, id uint64, in models.TemplateInput) (models.Template, error) {
	in, err := validTemplate(in)
	if err != nil {
		return models.Template{}, err
	}
	if err := s.Templates.Update(ctx, id, in); err != nil {
		return models.Template{}, err
	}
	s.audit(ctx, "template.update", fmt.Sprint(id))
	return s.Templates.GetByID(ctx, id)
}

func (s *ContentService) DeleteTemplate(ctx context.Context, id uint64) error {
	if err := s.Templates.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "template.delete", fmt.Sprint(id))
	return nil
}
