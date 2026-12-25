package services

import (
	"context"
	"strconv"

	"memora/backend/internal/config"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
)

type SettingsService struct {
	repo *repositories.SettingsRepository
	cfg  *config.Config
}

func NewSettingsService(repo *repositories.SettingsRepository, cfg *config.Config) *SettingsService {
	return &SettingsService{repo: repo, cfg: cfg}
}

// Seed writes environment defaults for keys that are not stored yet.
func (s *SettingsService) Seed(ctx context.Context) error {
	return s.repo.EnsureDefaults(ctx, map[string]string{
		"app_name":                "Memora",
		"tagline":                 "Keep Your Little Moments.",
		"photo_retention_hours":   strconv.Itoa(s.cfg.PhotoRetentionHours),
		"share_retention_days":    strconv.Itoa(s.cfg.ShareRetentionDays),
		"room_expiration_minutes": strconv.Itoa(s.cfg.RoomExpirationMinutes),
		"max_room_capacity":       "8",
		"max_upload_bytes":        strconv.FormatInt(s.cfg.MaxUploadBytes, 10),
		"maintenance_mode":        "false",
	})
}

func (s *SettingsService) Public(ctx context.Context) (models.PublicSettings, error) {
	m, err := s.repo.All(ctx)
	if err != nil {
		return models.PublicSettings{}, err
	}
	return models.PublicSettings{
		AppName:               str(m, "app_name", "Memora"),
		Tagline:               str(m, "tagline", "Keep Your Little Moments."),
		PhotoRetentionHours:   num(m, "photo_retention_hours", s.cfg.PhotoRetentionHours),
		ShareRetentionDays:    num(m, "share_retention_days", s.cfg.ShareRetentionDays),
		RoomExpirationMinutes: num(m, "room_expiration_minutes", s.cfg.RoomExpirationMinutes),
		MaxRoomCapacity:       num(m, "max_room_capacity", 8),
		MaxUploadBytes:        int64(num(m, "max_upload_bytes", int(s.cfg.MaxUploadBytes))),
		MaintenanceMode:       m["maintenance_mode"] == "true",
	}, nil
}

func str(m map[string]string, k, fallback string) string {
	if v, ok := m[k]; ok && v != "" {
		return v
	}
	return fallback
}

func num(m map[string]string, k string, fallback int) int {
	if n, err := strconv.Atoi(m[k]); err == nil {
		return n
	}
	return fallback
}
