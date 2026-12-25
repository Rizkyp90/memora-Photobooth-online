package services

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"net/http"

	xdraw "golang.org/x/image/draw"

	"memora/backend/internal/apperr"
)

const (
	maxPhotoSide   = 6000
	maxPhotoPixels = 24_000_000
	storedMaxSide  = 2400
	previewMaxSide = 720
	storedQuality  = 90
	previewQuality = 80
)

type processedPhoto struct {
	Original []byte
	Preview  []byte
	Width    int
	Height   int
}

// processPhoto validates an uploaded image and re-encodes it. Re-encoding drops
// metadata such as location data, and caps the stored size.
func processPhoto(data []byte) (processedPhoto, error) {
	var out processedPhoto
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	if _, ok := imageTypes[http.DetectContentType(head)]; !ok {
		return out, apperr.Invalid("Photos must be PNG, JPEG or WebP images.")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return out, apperr.Invalid("That photo could not be read.")
	}
	if cfg.Width < 16 || cfg.Height < 16 || cfg.Width > maxPhotoSide || cfg.Height > maxPhotoSide || cfg.Width*cfg.Height > maxPhotoPixels {
		return out, apperr.Invalid("That photo has an unsupported size.")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return out, apperr.Invalid("That photo could not be read.")
	}

	full := fitWithin(src, storedMaxSide)
	if out.Original, err = encodeJPEG(full, storedQuality); err != nil {
		return out, err
	}
	if out.Preview, err = encodeJPEG(fitWithin(full, previewMaxSide), previewQuality); err != nil {
		return out, err
	}
	b := full.Bounds()
	out.Width, out.Height = b.Dx(), b.Dy()
	return out, nil
}

// fitWithin scales down so the longest side is at most max. Smaller images are
// returned unchanged.
func fitWithin(src image.Image, max int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= max && h <= max {
		return src
	}
	if w >= h {
		h = h * max / w
		w = max
	} else {
		w = w * max / h
		h = max
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}

func encodeJPEG(src image.Image, quality int) ([]byte, error) {
	b := src.Bounds()
	flat := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(flat, flat.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), src, b.Min, draw.Over)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, flat, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
