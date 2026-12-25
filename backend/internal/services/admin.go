package services

import (
	"context"
	"io/fs"
	"log/slog"
	"path/filepath"

	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
	"memora/backend/internal/storage"
)

// AdminService backs the admin rooms, gallery and storage screens. It only
// touches user content, never the admin managed catalog assets.
type AdminService struct {
	admin     *repositories.AdminRepository
	files     storage.Store
	photoRoot string
	assetRoot string
}

func NewAdminService(admin *repositories.AdminRepository, files storage.Store, photoRoot, assetRoot string) *AdminService {
	return &AdminService{admin: admin, files: files, photoRoot: photoRoot, assetRoot: assetRoot}
}

// Sessions lists stored sessions for the admin gallery.
func (a *AdminService) Sessions(ctx context.Context, filter string, limit int) ([]models.AdminSession, error) {
	switch filter {
	case "", "all":
		filter = "all"
	case "solo", "group", "finished", "expired":
	default:
		filter = "all"
	}
	if limit < 1 || limit > 200 {
		limit = 100
	}
	return a.admin.Sessions(ctx, filter, limit)
}

// DeleteSession removes a session, everything attached to it in the database,
// and its stored photos and exports. Admin assets are never part of a session.
func (a *AdminService) DeleteSession(ctx context.Context, id string) error {
	keys, err := a.admin.SessionFileKeys(ctx, id)
	if err != nil {
		return err
	}
	if err := a.admin.DeleteSession(ctx, id); err != nil {
		return err
	}
	for _, key := range keys {
		if err := a.files.Delete(ctx, key); err != nil {
			slog.Warn("session file not removed", "key", key, "error", err)
		}
	}
	return nil
}

// RoomHistory lists recent rooms for the admin rooms screen.
func (a *AdminService) RoomHistory(ctx context.Context, limit int) ([]models.AdminRoomRecord, error) {
	if limit < 1 || limit > 200 {
		limit = 60
	}
	return a.admin.RoomHistory(ctx, limit)
}

// CloseRoomRecord marks a room closed when it has no live state left.
func (a *AdminService) CloseRoomRecord(ctx context.Context, code string) (bool, error) {
	return a.admin.CloseRoomRecord(ctx, code)
}

// PopularTemplates ranks the catalog by how often each template was used.
func (a *AdminService) PopularTemplates(ctx context.Context, limit int) ([]models.PopularTemplate, error) {
	return a.admin.PopularTemplates(ctx, limit)
}

// Usage counts the files on disk. It walks only the two managed roots.
func (a *AdminService) Usage(ctx context.Context) models.StorageUsage {
	var u models.StorageUsage
	walk := func(root string, visit func(dir, name string, bytes int64)) {
		if root == "" {
			return
		}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return nil
			}
			visit(filepath.Dir(rel), d.Name(), info.Size())
			return nil
		})
		if err != nil && ctx.Err() == nil {
			slog.Warn("storage walk incomplete", "root", root, "error", err)
		}
	}
	walk(a.photoRoot, func(dir, _ string, bytes int64) {
		switch filepath.ToSlash(dir) {
		case "compositions":
			u.CompositionFiles++
			u.CompositionBytes += bytes
		default: // original and preview
			u.PhotoFiles++
			u.PhotoBytes += bytes
		}
	})
	walk(a.assetRoot, func(_, _ string, bytes int64) {
		u.AssetFiles++
		u.AssetBytes += bytes
	})
	return u
}
