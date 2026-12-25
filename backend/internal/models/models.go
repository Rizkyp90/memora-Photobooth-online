// Package models holds plain data types shared between layers.
package models

type Category struct {
	ID        uint64 `json:"id"`
	Kind      string `json:"kind"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	IsActive  bool   `json:"isActive"`
}

type PublicSettings struct {
	AppName                string   `json:"appName"`
	Tagline                string   `json:"tagline"`
	PhotoRetentionHours    int      `json:"photoRetentionHours"`
	ShareRetentionDays     int      `json:"shareRetentionDays"`
	RoomExpirationMinutes  int      `json:"roomExpirationMinutes"`
	MaxRoomCapacity        int      `json:"maxRoomCapacity"`
	MaxUploadBytes         int64    `json:"maxUploadBytes"`
	AllowedImageFormats    []string `json:"allowedImageFormats"`
	DefaultShareVisibility string   `json:"defaultShareVisibility"`
	MaintenanceMode        bool     `json:"maintenanceMode"`
}
