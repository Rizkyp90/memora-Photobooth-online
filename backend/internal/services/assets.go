package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
	"memora/backend/internal/storage"
)

const (
	maxImageSide   = 8000
	maxImagePixels = 40_000_000
	thumbWidth     = 480
)

var imageTypes = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp"}
var fontTypes = map[string]string{"font/woff2": ".woff2", "font/woff": ".woff", "font/ttf": ".ttf", "font/otf": ".otf"}

type AssetService struct {
	repo  *repositories.AssetRepository
	files storage.Store
}

func NewAssetService(repo *repositories.AssetRepository, files storage.Store) *AssetService {
	return &AssetService{repo: repo, files: files}
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // the OS random source failing is unrecoverable
	}
	return hex.EncodeToString(b)
}

// Save validates and stores an upload. The content is sniffed, never trusted
// from the file name or from a client supplied type. Backdrops also get a
// smaller thumbnail, returned as the second value (nil when not needed).
func (s *AssetService) Save(ctx context.Context, kind string, data []byte) (models.Asset, *models.Asset, error) {
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	a := models.Asset{Kind: kind, MimeType: http.DetectContentType(head), SizeBytes: uint64(len(data))}

	var ext string
	var ok bool
	switch kind {
	case "backdrop", "sticker":
		if ext, ok = imageTypes[a.MimeType]; !ok {
			return a, nil, apperr.Invalid("Upload a PNG, JPEG or WebP image.")
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return a, nil, apperr.Invalid("That image could not be read. It may be damaged.")
		}
		if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxImageSide || cfg.Height > maxImageSide || cfg.Width*cfg.Height > maxImagePixels {
			return a, nil, apperr.Invalid(fmt.Sprintf("Images can be at most %d pixels on a side.", maxImageSide))
		}
		w, h := uint32(cfg.Width), uint32(cfg.Height)
		a.Width, a.Height = &w, &h
	case "font":
		if ext, ok = fontTypes[a.MimeType]; !ok {
			return a, nil, apperr.Invalid("Upload a WOFF2, WOFF, TTF or OTF font file.")
		}
	default:
		return a, nil, apperr.Invalid("Unsupported asset type.")
	}

	saved, err := s.persist(ctx, a, ext, data)
	if err != nil {
		return a, nil, err
	}
	if kind != "backdrop" {
		return saved, nil, nil
	}
	thumbData, err := makeThumbnail(data)
	if err != nil || thumbData == nil {
		if err != nil {
			slog.Warn("thumbnail skipped", "error", err)
		}
		return saved, nil, nil
	}
	tw := uint32(thumbWidth)
	thumb, err := s.persist(ctx, models.Asset{Kind: "thumbnail", MimeType: "image/jpeg", SizeBytes: uint64(len(thumbData)), Width: &tw}, ".jpg", thumbData)
	if err != nil {
		slog.Warn("thumbnail not stored", "error", err)
		return saved, nil, nil
	}
	return saved, &thumb, nil
}

func (s *AssetService) persist(ctx context.Context, a models.Asset, ext string, data []byte) (models.Asset, error) {
	sum := sha256.Sum256(data)
	a.SHA256 = hex.EncodeToString(sum[:])
	a.StorageKey = a.Kind + "/" + randHex(16) + ext
	if err := s.files.Put(ctx, a.StorageKey, bytes.NewReader(data)); err != nil {
		return a, err
	}
	id, err := s.repo.Insert(ctx, a)
	if err != nil {
		_ = s.files.Delete(ctx, a.StorageKey)
		return a, err
	}
	a.ID = id
	return a, nil
}

// Remove deletes asset rows and their files. Problems are logged, not returned,
// because the item that used the asset is already gone.
func (s *AssetService) Remove(ctx context.Context, ids ...uint64) {
	for _, id := range ids {
		a, err := s.repo.Get(ctx, id)
		if err != nil {
			continue
		}
		if err := s.repo.Delete(ctx, id); err != nil {
			slog.Warn("asset row not removed", "id", id, "error", err)
			continue
		}
		if err := s.files.Delete(ctx, a.StorageKey); err != nil {
			slog.Warn("asset file not removed", "id", id, "error", err)
		}
	}
}

func (s *AssetService) Open(ctx context.Context, id uint64) (models.Asset, io.ReadCloser, error) {
	a, err := s.repo.Get(ctx, id)
	if err != nil {
		return a, nil, err
	}
	rc, err := s.files.Open(ctx, a.StorageKey)
	if err != nil {
		return a, nil, apperr.ErrNotFound
	}
	return a, rc, nil
}

// makeThumbnail returns nil when the image is already small.
func makeThumbnail(data []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	if b.Dx() <= thumbWidth {
		return nil, nil
	}
	h := b.Dy() * thumbWidth / b.Dx()
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, thumbWidth, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
