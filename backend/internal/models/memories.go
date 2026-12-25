package models

import "time"

// ---- gallery

// GalleryItem is one past session in the visitor's own gallery.
type GalleryItem struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Mode       string    `json:"mode"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"createdAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
	PhotoCount int       `json:"photoCount"`
	Finished   bool      `json:"finished"`
	Shared     bool      `json:"shared"`
	PreviewURL string    `json:"previewUrl"`
}

// ---- guestbook

type GuestbookSettings struct {
	Enabled           bool `json:"enabled"`
	Public            bool `json:"public"`
	AllowAnonymous    bool `json:"allowAnonymous"`
	AcceptingMessages bool `json:"acceptingMessages"`
	// Blocked is set by an admin and cannot be changed by the owner.
	Blocked bool `json:"blocked"`
}

type GuestbookSettingsInput struct {
	Enabled           *bool `json:"enabled"`
	Public            *bool `json:"public"`
	AllowAnonymous    *bool `json:"allowAnonymous"`
	AcceptingMessages *bool `json:"acceptingMessages"`
}

type GuestbookEntry struct {
	ID        string         `json:"id"`
	Author    string         `json:"author"`
	Message   string         `json:"message"`
	CreatedAt time.Time      `json:"createdAt"`
	Reactions map[string]int `json:"reactions"`
}

// ModerationEntry adds what only the owner or an admin may see.
type ModerationEntry struct {
	GuestbookEntry
	Hidden  bool `json:"hidden"`
	Reports int  `json:"reports"`
}

type AdminGuestbookEntry struct {
	ModerationEntry
	ShareID string `json:"shareId"`
	Blocked bool   `json:"blocked"`
	Live    bool   `json:"live"`
}

type GuestbookView struct {
	Title             string           `json:"title"`
	Caption           string           `json:"caption"`
	PreviewURL        string           `json:"previewUrl"`
	ExpiresAt         time.Time        `json:"expiresAt"`
	IsOwner           bool             `json:"isOwner"`
	Readable          bool             `json:"readable"`
	Public            bool             `json:"public"`
	AllowAnonymous    bool             `json:"allowAnonymous"`
	AcceptingMessages bool             `json:"acceptingMessages"`
	Entries           []GuestbookEntry `json:"entries"`
}

type GuestbookPost struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	// Website is a honeypot. People never see the field, simple bots fill it.
	Website string `json:"website"`
}
