package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
)

const (
	maxDocumentBytes = 256 * 1024
	maxElements      = 150
	maxCoordinate    = 20000
)

var elementID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

type CompositionService struct {
	repo     *repositories.CompositionRepository
	sessions *repositories.SessionRepository
}

func NewCompositionService(repo *repositories.CompositionRepository, sessions *repositories.SessionRepository) *CompositionService {
	return &CompositionService{repo: repo, sessions: sessions}
}

func (s *CompositionService) Get(ctx context.Context, sess models.PhotoSession) (models.Composition, error) {
	return s.repo.Get(ctx, sess.ID)
}

type docShape struct {
	Version  int `json:"version"`
	Width    int `json:"width"`
	Height   int `json:"height"`
	Elements []struct {
		ID       string  `json:"id"`
		Type     string  `json:"type"`
		X        float64 `json:"x"`
		Y        float64 `json:"y"`
		Width    float64 `json:"width"`
		Height   float64 `json:"height"`
		Rotation float64 `json:"rotation"`
		PhotoID  string  `json:"photoId"`
		Text     string  `json:"text"`
		Font     string  `json:"fontFamily"`
	} `json:"elements"`
}

func finite(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > maxCoordinate {
			return false
		}
	}
	return true
}

// validateDocument checks the editor document before it is stored. The server
// never renders it, so the aim is bounded, well formed data that only refers to
// photos this session owns.
func validateDocument(raw json.RawMessage, sess models.PhotoSession) (int, int, error) {
	if len(raw) == 0 || len(raw) > maxDocumentBytes {
		return 0, 0, apperr.Invalid("The design is empty or too large to save.")
	}
	var d docShape
	if err := json.Unmarshal(raw, &d); err != nil {
		return 0, 0, apperr.Invalid("The design could not be read.")
	}
	if d.Version != 1 || d.Width < 200 || d.Width > 4000 || d.Height < 200 || d.Height > 6000 {
		return 0, 0, apperr.Invalid("The canvas size is not supported.")
	}
	if len(d.Elements) > maxElements {
		return 0, 0, apperr.Invalid(fmt.Sprintf("A design can have at most %d items.", maxElements))
	}
	owned := map[string]bool{}
	for _, p := range sess.Photos {
		owned[p.ID] = true
	}
	seen := map[string]bool{}
	for _, e := range d.Elements {
		if !elementID.MatchString(e.ID) || seen[e.ID] {
			return 0, 0, apperr.Invalid("An item in the design has an invalid or repeated id.")
		}
		seen[e.ID] = true
		if !finite(e.X, e.Y, e.Width, e.Height, e.Rotation) || e.Width < 0 || e.Height < 0 {
			return 0, 0, apperr.Invalid("An item in the design has an invalid size or position.")
		}
		switch e.Type {
		case "photo":
			if !owned[e.PhotoID] {
				return 0, 0, apperr.Invalid("The design uses a photo that is not part of this session.")
			}
		case "sticker", "shape":
		case "text":
			if len([]rune(e.Text)) > 500 || len([]rune(e.Font)) > 80 {
				return 0, 0, apperr.Invalid("A text item is too long.")
			}
		default:
			return 0, 0, apperr.Invalid("The design contains an unknown item type.")
		}
	}
	return d.Width, d.Height, nil
}

func (s *CompositionService) Save(ctx context.Context, sess models.PhotoSession, in models.CompositionInput) (int, error) {
	if !templateModes[in.Mode] {
		return 0, apperr.Invalid("Choose strip, polaroid or custom.")
	}
	w, h, err := validateDocument(in.Document, sess)
	if err != nil {
		return 0, err
	}
	return s.repo.Save(ctx, sess.ID, randHex(16), in, w, h, sess.TemplateID)
}
