package services

import (
	"context"
	"errors"
	"sort"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
)

// GalleryService describes the sessions a browser can prove it owns.
type GalleryService struct {
	compositions *repositories.CompositionRepository
	shares       *repositories.ShareRepository
}

func NewGalleryService(c *repositories.CompositionRepository, s *repositories.ShareRepository) *GalleryService {
	return &GalleryService{compositions: c, shares: s}
}

// Item turns an authorized session into a gallery card. ok is false for a
// session without any photo, which there is nothing to show for.
func (g *GalleryService) Item(ctx context.Context, sess models.PhotoSession) (item models.GalleryItem, ok bool, err error) {
	if len(sess.Photos) == 0 {
		return item, false, nil
	}
	item = models.GalleryItem{ID: sess.ID, Kind: sess.Kind, Mode: sess.Mode, Title: sess.Title,
		CreatedAt: sess.CreatedAt, ExpiresAt: sess.ExpiresAt, PhotoCount: len(sess.Photos), PreviewURL: sess.Photos[0].PreviewURL}
	comp, err := g.compositions.Get(ctx, sess.ID)
	if errors.Is(err, apperr.ErrNotFound) {
		return item, true, nil
	}
	if err != nil {
		return item, false, err
	}
	item.Mode = comp.Mode
	if comp.HasExport {
		item.Finished = true
		// The version keeps the browser from showing an outdated picture.
		item.PreviewURL = "/api/sessions/" + sess.ID + "/composition/export?variant=preview&v=" + comp.UpdatedAt.Format("20060102150405.000")
	}
	item.Shared, err = g.shares.HasLive(ctx, comp.ID)
	return item, true, err
}

// SortNewestFirst orders gallery cards by creation time.
func SortNewestFirst(items []models.GalleryItem) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
}
