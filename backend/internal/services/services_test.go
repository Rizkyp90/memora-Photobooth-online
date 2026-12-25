package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"memora/backend/internal/apperr"
	"memora/backend/internal/config"
	"memora/backend/internal/models"
)

func testAuth(t *testing.T) *AdminAuth {
	t.Helper()
	a, err := NewAdminAuth(&config.Config{AdminUsername: "root", AdminPassword: "correct horse battery", SessionSecret: "0123456789abcdef0123456789abcdef", AdminSessionHours: 1})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAdminAuth(t *testing.T) {
	a := testAuth(t)
	if !a.Verify("root", "correct horse battery") || a.Verify("root", "nope") || a.Verify("admin", "correct horse battery") {
		t.Fatal("credential check wrong")
	}
	tok, sess, err := a.Issue()
	if err != nil {
		t.Fatal(err)
	}
	got, ok := a.Parse(tok)
	if !ok || got.ID != sess.ID {
		t.Fatal("valid token rejected")
	}
	if _, ok := a.Parse(tok + "x"); ok {
		t.Fatal("tampered signature accepted")
	}
	if _, ok := a.Parse("garbage"); ok {
		t.Fatal("garbage accepted")
	}
	if !a.CSRFValid(sess, a.CSRFToken(sess)) || a.CSRFValid(sess, "") || a.CSRFValid(sess, "wrong") {
		t.Fatal("csrf check wrong")
	}
	a.Revoke(sess)
	if _, ok := a.Parse(tok); ok {
		t.Fatal("revoked token accepted")
	}
	other := testAuth(t)
	other.secret = []byte("a completely different secret value!")
	if _, ok := other.Parse(tok); ok {
		t.Fatal("token from another secret accepted")
	}
}

func TestExpiredToken(t *testing.T) {
	a := testAuth(t)
	a.ttl = -time.Minute
	tok, _, _ := a.Issue()
	if _, ok := a.Parse(tok); ok {
		t.Fatal("expired token accepted")
	}
}

func isInvalid(err error) bool {
	var inv apperr.Invalid
	return errors.As(err, &inv)
}

func TestValidators(t *testing.T) {
	good := models.FrameInput{Title: "Strip", CanvasWidth: 600, CanvasHeight: 1800, BackgroundColor: "#FFFFFF",
		Slots: []models.FrameSlot{{X: 30, Y: 30, Width: 540, Height: 400, AspectRatio: "4:3"}}}
	if _, err := validFrame(good); err != nil {
		t.Fatal(err)
	}
	bad := good
	bad.Slots = []models.FrameSlot{{X: 100, Y: 30, Width: 540, Height: 400}}
	if _, err := validFrame(bad); !isInvalid(err) {
		t.Fatal("slot outside canvas accepted")
	}
	bad = good
	bad.BackgroundColor = "white"
	if _, err := validFrame(bad); !isInvalid(err) {
		t.Fatal("bad color accepted")
	}

	fid := uint64(1)
	if _, err := validTemplate(models.TemplateInput{Title: "t", Mode: "strip", IsPublished: true}); !isInvalid(err) {
		t.Fatal("publishing without a frame accepted")
	}
	if _, err := validTemplate(models.TemplateInput{Title: "t", Mode: "strip", IsPublished: true, FrameID: &fid}); err != nil {
		t.Fatal(err)
	}
	if _, err := validTemplate(models.TemplateInput{Title: "t", Mode: "weird"}); !isInvalid(err) {
		t.Fatal("bad mode accepted")
	}
	if _, err := validFilter(models.FilterInput{Title: "x", Params: json.RawMessage(`[1]`)}); !isInvalid(err) {
		t.Fatal("non object params accepted")
	}
	if _, err := validFilter(models.FilterInput{Title: "x", Params: json.RawMessage(`{"a":1}`), DefaultIntensity: 101}); !isInvalid(err) {
		t.Fatal("intensity over 100 accepted")
	}
	s, err := validSticker(models.StickerInput{Title: "s", Tags: []string{" Heart ", "heart", "", "Star"}})
	if err != nil || len(s.Tags) != 2 {
		t.Fatalf("tags not normalised: %v %v", s.Tags, err)
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{"Soft Pink!": "soft-pink", "  ": "item", "Café Rétro 2": "caf-r-tro-2"} {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q)=%q want %q", in, got, want)
		}
	}
}

func TestThumbnail(t *testing.T) {
	big := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	for x := 0; x < 1200; x += 7 {
		big.Set(x, x%800, color.RGBA{255, 0, 0, 255})
	}
	var buf bytes.Buffer
	png.Encode(&buf, big)
	out, err := makeThumbnail(buf.Bytes())
	if err != nil || out == nil {
		t.Fatalf("expected a thumbnail: %v", err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || cfg.Width != thumbWidth || cfg.Height != 320 {
		t.Fatalf("unexpected thumbnail %+v %v", cfg, err)
	}
	small := image.NewRGBA(image.Rect(0, 0, 100, 100))
	buf.Reset()
	png.Encode(&buf, small)
	if out, _ := makeThumbnail(buf.Bytes()); out != nil {
		t.Fatal("small images should not get a thumbnail")
	}
}
