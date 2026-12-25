package models

import (
	"encoding/json"
	"fmt"
	"time"
)

// AssetURL is the public address of an admin managed file. Storage paths are never exposed.
func AssetURL(id uint64) string { return fmt.Sprintf("/api/assets/%d/file", id) }

func OptAssetURL(id *uint64) string {
	if id == nil {
		return ""
	}
	return AssetURL(*id)
}

type Asset struct {
	ID         uint64  `json:"id"`
	Kind       string  `json:"kind"`
	StorageKey string  `json:"-"`
	MimeType   string  `json:"mimeType"`
	SizeBytes  uint64  `json:"sizeBytes"`
	Width      *uint32 `json:"width"`
	Height     *uint32 `json:"height"`
	SHA256     string  `json:"-"`
}

type Backdrop struct {
	ID               uint64    `json:"id"`
	CategoryID       *uint64   `json:"categoryId"`
	CategoryName     *string   `json:"categoryName"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	AssetID          uint64    `json:"-"`
	ThumbnailAssetID *uint64   `json:"-"`
	IsActive         bool      `json:"isActive"`
	ImageURL         string    `json:"imageUrl"`
	ThumbnailURL     string    `json:"thumbnailUrl"`
	CreatedAt        time.Time `json:"createdAt"`
}

func (b *Backdrop) ResolveURLs() {
	b.ImageURL = AssetURL(b.AssetID)
	b.ThumbnailURL = b.ImageURL
	if b.ThumbnailAssetID != nil {
		b.ThumbnailURL = AssetURL(*b.ThumbnailAssetID)
	}
}

type Sticker struct {
	ID           uint64   `json:"id"`
	CategoryID   *uint64  `json:"categoryId"`
	CategoryName *string  `json:"categoryName"`
	Title        string   `json:"title"`
	Tags         []string `json:"tags"`
	AssetID      uint64   `json:"-"`
	IsActive     bool     `json:"isActive"`
	ImageURL     string   `json:"imageUrl"`
}

type Font struct {
	ID       uint64 `json:"id"`
	Family   string `json:"family"`
	Category string `json:"category"`
	AssetID  uint64 `json:"-"`
	IsActive bool   `json:"isActive"`
	FileURL  string `json:"fileUrl"`
}

type Filter struct {
	ID               uint64          `json:"id"`
	Slug             string          `json:"slug"`
	Title            string          `json:"title"`
	Params           json.RawMessage `json:"params"`
	DefaultIntensity int             `json:"defaultIntensity"`
	SortOrder        int             `json:"sortOrder"`
	IsActive         bool            `json:"isActive"`
}

type FrameSlot struct {
	X           int     `json:"x"`
	Y           int     `json:"y"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Rotation    float64 `json:"rotation"`
	AspectRatio string  `json:"aspectRatio"`
}

type Frame struct {
	ID              uint64      `json:"id"`
	Slug            string      `json:"slug"`
	Title           string      `json:"title"`
	CanvasWidth     int         `json:"canvasWidth"`
	CanvasHeight    int         `json:"canvasHeight"`
	BorderWidth     int         `json:"borderWidth"`
	SlotSpacing     int         `json:"slotSpacing"`
	BackgroundColor string      `json:"backgroundColor"`
	IsActive        bool        `json:"isActive"`
	Slots           []FrameSlot `json:"slots"`
}

type TemplateElement struct {
	StickerID  uint64          `json:"stickerId"`
	StickerURL string          `json:"stickerUrl"`
	Props      json.RawMessage `json:"props"`
	ZIndex     int             `json:"zIndex"`
}

type Template struct {
	ID            uint64            `json:"id"`
	Slug          string            `json:"slug"`
	Title         string            `json:"title"`
	CategoryID    *uint64           `json:"categoryId"`
	CategoryName  *string           `json:"categoryName"`
	FrameID       *uint64           `json:"frameId"`
	BackdropID    *uint64           `json:"backdropId"`
	DefaultFontID *uint64           `json:"defaultFontId"`
	Mode          string            `json:"mode"`
	IsPublished   bool              `json:"isPublished"`
	UsesCount     uint32            `json:"usesCount"`
	BackdropURL   string            `json:"backdropUrl"`
	Frame         *Frame            `json:"frame"`
	Elements      []TemplateElement `json:"elements"`
}

// Inputs. Validation lives in the service layer.

type CategoryInput struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	IsActive  *bool  `json:"isActive"`
}

type BackdropInput struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	CategoryID  *uint64 `json:"categoryId"`
	IsActive    *bool   `json:"isActive"`
}

type StickerInput struct {
	Title      string   `json:"title"`
	Tags       []string `json:"tags"`
	CategoryID *uint64  `json:"categoryId"`
	IsActive   *bool    `json:"isActive"`
}

type FontInput struct {
	Family   string `json:"family"`
	Category string `json:"category"`
	IsActive *bool  `json:"isActive"`
}

type FilterInput struct {
	Title            string          `json:"title"`
	Params           json.RawMessage `json:"params"`
	DefaultIntensity int             `json:"defaultIntensity"`
	SortOrder        int             `json:"sortOrder"`
	IsActive         *bool           `json:"isActive"`
}

type FrameInput struct {
	Title           string      `json:"title"`
	CanvasWidth     int         `json:"canvasWidth"`
	CanvasHeight    int         `json:"canvasHeight"`
	BorderWidth     int         `json:"borderWidth"`
	SlotSpacing     int         `json:"slotSpacing"`
	BackgroundColor string      `json:"backgroundColor"`
	IsActive        *bool       `json:"isActive"`
	Slots           []FrameSlot `json:"slots"`
}

type TemplateElementInput struct {
	StickerID uint64          `json:"stickerId"`
	Props     json.RawMessage `json:"props"`
	ZIndex    int             `json:"zIndex"`
}

type TemplateInput struct {
	Title         string                 `json:"title"`
	CategoryID    *uint64                `json:"categoryId"`
	FrameID       *uint64                `json:"frameId"`
	BackdropID    *uint64                `json:"backdropId"`
	DefaultFontID *uint64                `json:"defaultFontId"`
	Mode          string                 `json:"mode"`
	IsPublished   bool                   `json:"isPublished"`
	Elements      []TemplateElementInput `json:"elements"`
}

// ---- photo sessions (anonymous, user content)

type Photo struct {
	ID            string    `json:"id"`
	ParticipantID string    `json:"participantId,omitempty"`
	SlotIndex     int       `json:"slot"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	PreviewURL    string    `json:"previewUrl"`
	OriginalURL   string    `json:"originalUrl"`
	OriginalKey   string    `json:"-"`
	PreviewKey    string    `json:"-"`
	SizeBytes     uint64    `json:"-"`
	CreatedAt     time.Time `json:"createdAt"`
}

func (p *Photo) ResolveURLs(sessionID string) {
	base := "/api/sessions/" + sessionID + "/photos/" + p.ID + "/file"
	p.PreviewURL = base + "?variant=preview"
	p.OriginalURL = base + "?variant=original"
}

type PhotoSession struct {
	ID               string    `json:"id"`
	Kind             string    `json:"kind"`
	Title            string    `json:"title"`
	Mode             string    `json:"mode"`
	PhotoCount       int       `json:"photoCount"`
	CountdownSeconds int       `json:"countdownSeconds"`
	TemplateID       *uint64   `json:"-"`
	TemplateSlug     *string   `json:"templateSlug"`
	BackdropID       *uint64   `json:"backdropId"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
	ExpiresAt        time.Time `json:"expiresAt"`
	RoomCode         *string   `json:"roomCode"`
	PerPerson        *int      `json:"perPerson"`
	Photos           []Photo   `json:"photos"`
}

type SessionInput struct {
	PhotoCount       int     `json:"photoCount"`
	CountdownSeconds int     `json:"countdownSeconds"`
	TemplateSlug     string  `json:"templateSlug"`
	BackdropID       *uint64 `json:"backdropId"`
}

// SessionSelection changes the template, backdrop or title. An empty value clears it.
type SessionSelection struct {
	TemplateSlug *string `json:"templateSlug"`
	BackdropID   *uint64 `json:"backdropId"`
	Title        *string `json:"title"`
}

// ---- compositions

type Composition struct {
	ID           string          `json:"id"`
	Mode         string          `json:"mode"`
	CanvasWidth  int             `json:"canvasWidth"`
	CanvasHeight int             `json:"canvasHeight"`
	Document     json.RawMessage `json:"document"`
	Version      int             `json:"version"`
	HasExport    bool            `json:"hasExport"`
	UpdatedAt    time.Time       `json:"updatedAt"`
}

type CompositionInput struct {
	Mode        string          `json:"mode"`
	Document    json.RawMessage `json:"document"`
	BaseVersion int             `json:"baseVersion"`
}

// ---- sharing

type Share struct {
	ID         string     `json:"id"`
	Caption    string     `json:"caption"`
	Visibility string     `json:"visibility"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	RevokedAt  *time.Time `json:"revokedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	Active     bool       `json:"active"`

	Guestbook GuestbookSettings `json:"guestbook"`
}

type ShareInput struct {
	Caption    *string `json:"caption"`
	Visibility *string `json:"visibility"`

	Guestbook *GuestbookSettingsInput `json:"guestbook"`
}

// ShareRecord is a share together with what is needed to serve it.
type ShareRecord struct {
	Share
	CompositionID string
	SessionID     string
	SessionTitle  string
	ExportKey     *string
	PreviewKey    *string
}

type PublicShare struct {
	Title      string    `json:"title"`
	Guestbook  bool      `json:"guestbook"`
	Caption    string    `json:"caption"`
	Visibility string    `json:"visibility"`
	CreatedAt  time.Time `json:"createdAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
	ImageURL   string    `json:"imageUrl"`
	PreviewURL string    `json:"previewUrl"`
}
