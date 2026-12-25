package services

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func encodePNG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x += 13 {
		img.Set(x, x%h, color.RGBA{200, 50, 90, 255})
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func TestProcessPhotoResizesAndReencodes(t *testing.T) {
	out, err := processPhoto(encodePNG(3000, 2000))
	if err != nil {
		t.Fatal(err)
	}
	if out.Width != 2400 || out.Height != 1600 {
		t.Fatalf("stored size %dx%d", out.Width, out.Height)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out.Preview))
	if err != nil || format != "jpeg" || cfg.Width != 720 || cfg.Height != 480 {
		t.Fatalf("preview %+v %s %v", cfg, format, err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Original)); err != nil {
		t.Fatal("original is not a valid jpeg")
	}
}

func TestProcessPhotoKeepsSmallImages(t *testing.T) {
	out, err := processPhoto(encodePNG(640, 480))
	if err != nil || out.Width != 640 || out.Height != 480 {
		t.Fatalf("%+v %v", out, err)
	}
}

func TestProcessPhotoRejectsBadInput(t *testing.T) {
	cases := map[string][]byte{
		"text":      []byte("definitely not an image"),
		"svg":       []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"empty":     nil,
		"too large": encodePNG(7000, 7000),
		"tiny":      encodePNG(4, 4),
	}
	for name, data := range cases {
		if _, err := processPhoto(data); !isInvalid(err) {
			t.Errorf("%s: expected an invalid input error, got %v", name, err)
		}
	}
}

func TestTokens(t *testing.T) {
	a, _ := newToken()
	b, _ := newToken()
	if a == b || len(a) < 40 {
		t.Fatal("tokens must be long and unique")
	}
	if hashToken(a) != hashToken(a) || hashToken(a) == hashToken(b) || len(hashToken(a)) != 64 {
		t.Fatal("hashing is wrong")
	}
}
