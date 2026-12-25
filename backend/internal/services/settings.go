package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"memora/backend/internal/apperr"
	"memora/backend/internal/config"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
)

// Settings keys stored in system_settings.
const (
	settingAppName           = "app_name"
	settingTagline           = "tagline"
	settingPhotoRetention    = "photo_retention_hours"
	settingShareRetention    = "share_retention_days"
	settingRoomExpiration    = "room_expiration_minutes"
	settingMaxRoomCapacity   = "max_room_capacity"
	settingMaxUploadBytes    = "max_upload_bytes"
	settingAllowedFormats    = "allowed_image_formats"
	settingShareVisibility   = "default_share_visibility"
	settingMaintenance       = "maintenance_mode"
	settingCleanupLastRun    = "cleanup_last_run"
	settingCleanupLastReport = "cleanup_last_report"
)

// imageFormatKeys maps the stored names to the MIME types they allow.
var imageFormatKeys = map[string]string{
	"jpeg": "image/jpeg",
	"png":  "image/png",
	"webp": "image/webp",
}

var imageFormatOrder = []string{"jpeg", "png", "webp"}

type SettingsService struct {
	repo *repositories.SettingsRepository
	cfg  *config.Config

	mu          sync.RWMutex
	maintenance bool
	checkedAt   time.Time
}

func NewSettingsService(repo *repositories.SettingsRepository, cfg *config.Config) *SettingsService {
	return &SettingsService{repo: repo, cfg: cfg}
}

// Seed writes environment defaults for keys that are not stored yet.
func (s *SettingsService) Seed(ctx context.Context) error {
	return s.repo.EnsureDefaults(ctx, map[string]string{
		settingAppName:         "Memora",
		settingTagline:         "Keep Your Little Moments.",
		settingPhotoRetention:  strconv.Itoa(s.cfg.PhotoRetentionHours),
		settingShareRetention:  strconv.Itoa(s.cfg.ShareRetentionDays),
		settingRoomExpiration:  strconv.Itoa(s.cfg.RoomExpirationMinutes),
		settingMaxRoomCapacity: "8",
		settingMaxUploadBytes:  strconv.FormatInt(s.cfg.MaxUploadBytes, 10),
		settingAllowedFormats:  "jpeg,png,webp",
		settingShareVisibility: "public",
		settingMaintenance:     "false",
	})
}

// Public is the settings every visitor may read.
func (s *SettingsService) Public(ctx context.Context) (models.PublicSettings, error) {
	m, err := s.repo.All(ctx)
	if err != nil {
		return models.PublicSettings{}, err
	}
	formats, _ := parseFormats(m[settingAllowedFormats])
	return models.PublicSettings{
		AppName:                str(m, settingAppName, "Memora"),
		Tagline:                str(m, settingTagline, "Keep Your Little Moments."),
		PhotoRetentionHours:    num(m, settingPhotoRetention, s.cfg.PhotoRetentionHours),
		ShareRetentionDays:     num(m, settingShareRetention, s.cfg.ShareRetentionDays),
		RoomExpirationMinutes:  num(m, settingRoomExpiration, s.cfg.RoomExpirationMinutes),
		MaxRoomCapacity:        num(m, settingMaxRoomCapacity, 8),
		MaxUploadBytes:         int64(num(m, settingMaxUploadBytes, int(s.cfg.MaxUploadBytes))),
		AllowedImageFormats:    formats,
		DefaultShareVisibility: str(m, settingShareVisibility, "public"),
		MaintenanceMode:        m[settingMaintenance] == "true",
	}, nil
}

// MaintenanceEnabled is cached for a few seconds so every state changing request
// does not query the database. An update clears the cache immediately.
func (s *SettingsService) MaintenanceEnabled(ctx context.Context) bool {
	s.mu.RLock()
	fresh := time.Since(s.checkedAt) < 15*time.Second
	value := s.maintenance
	s.mu.RUnlock()
	if fresh {
		return value
	}
	m, err := s.repo.All(ctx)
	if err != nil {
		return false
	}
	value = m[settingMaintenance] == "true"
	s.mu.Lock()
	s.maintenance, s.checkedAt = value, time.Now()
	s.mu.Unlock()
	return value
}

func (s *SettingsService) Admin(ctx context.Context) (models.AdminSettings, error) {
	m, err := s.repo.All(ctx)
	if err != nil {
		return models.AdminSettings{}, err
	}
	formats, _ := parseFormats(m[settingAllowedFormats])
	return models.AdminSettings{
		AppName:                str(m, settingAppName, "Memora"),
		Tagline:                str(m, settingTagline, "Keep Your Little Moments."),
		PhotoRetentionHours:    num(m, settingPhotoRetention, s.cfg.PhotoRetentionHours),
		ShareRetentionDays:     num(m, settingShareRetention, s.cfg.ShareRetentionDays),
		RoomExpirationMinutes:  num(m, settingRoomExpiration, s.cfg.RoomExpirationMinutes),
		MaxRoomCapacity:        num(m, settingMaxRoomCapacity, 8),
		MaxUploadBytes:         int64(num(m, settingMaxUploadBytes, int(s.cfg.MaxUploadBytes))),
		AllowedImageFormats:    formats,
		DefaultShareVisibility: str(m, settingShareVisibility, "public"),
		MaintenanceMode:        m[settingMaintenance] == "true",
		CleanupIntervalMinutes: s.cleanupIntervalMinutes(),
	}, nil
}

func (s *SettingsService) cleanupIntervalMinutes() int {
	if s.cfg.CleanupIntervalMinutes > 0 {
		return s.cfg.CleanupIntervalMinutes
	}
	return 60
}

// CleanupInterval is how often the retention job runs, in minutes.
func (s *SettingsService) CleanupInterval() int { return s.cleanupIntervalMinutes() }

// Update validates and stores the fields the admin sent, then returns the result.
func (s *SettingsService) Update(ctx context.Context, in models.AdminSettingsInput) (models.AdminSettings, error) {
	values, err := validateSettings(in)
	if err != nil {
		return models.AdminSettings{}, err
	}
	if err := s.repo.Set(ctx, values); err != nil {
		return models.AdminSettings{}, err
	}
	s.mu.Lock()
	s.checkedAt = time.Time{}
	s.mu.Unlock()
	return s.Admin(ctx)
}

// validateSettings turns an input into stored key values. It is pure, so the
// bounds can be tested without a database.
func validateSettings(in models.AdminSettingsInput) (map[string]string, error) {
	out := map[string]string{}
	if in.AppName != nil {
		name, err := cleanLine("Name", *in.AppName, 40)
		if err != nil {
			return nil, err
		}
		if name == "" {
			return nil, apperr.Invalid("The site name cannot be empty.")
		}
		out[settingAppName] = name
	}
	if in.Tagline != nil {
		tag, err := cleanLine("Tagline", *in.Tagline, 120)
		if err != nil {
			return nil, err
		}
		out[settingTagline] = tag
	}
	bounds := []struct {
		key      string
		value    *int
		min, max int
		label    string
		unit     string
	}{
		{settingPhotoRetention, in.PhotoRetentionHours, 1, 720, "Photo retention", "hours"},
		{settingShareRetention, in.ShareRetentionDays, 1, 365, "Share retention", "days"},
		{settingRoomExpiration, in.RoomExpirationMinutes, 5, 1440, "Room expiration", "minutes"},
		{settingMaxRoomCapacity, in.MaxRoomCapacity, 2, 8, "Room capacity", "people"},
	}
	for _, b := range bounds {
		if b.value == nil {
			continue
		}
		if *b.value < b.min || *b.value > b.max {
			return nil, apperr.Invalid(fmt.Sprintf("%s must be between %d and %d %s.", b.label, b.min, b.max, b.unit))
		}
		out[b.key] = strconv.Itoa(*b.value)
	}
	if in.MaxUploadBytes != nil {
		if *in.MaxUploadBytes < 256*1024 || *in.MaxUploadBytes > 50*1024*1024 {
			return nil, apperr.Invalid("The upload limit must be between 256 KB and 50 MB.")
		}
		out[settingMaxUploadBytes] = strconv.FormatInt(*in.MaxUploadBytes, 10)
	}
	if in.AllowedImageFormats != nil {
		formats, err := normaliseFormats(*in.AllowedImageFormats)
		if err != nil {
			return nil, err
		}
		if len(formats) == 0 {
			return nil, apperr.Invalid("Keep at least one image format.")
		}
		out[settingAllowedFormats] = strings.Join(formats, ",")
	}
	if in.DefaultShareVisibility != nil {
		v := strings.TrimSpace(*in.DefaultShareVisibility)
		if v != "public" && v != "private" {
			return nil, apperr.Invalid("Choose public or private as the default link.")
		}
		out[settingShareVisibility] = v
	}
	if in.MaintenanceMode != nil {
		out[settingMaintenance] = strconv.FormatBool(*in.MaintenanceMode)
	}
	return out, nil
}

// normaliseFormats keeps the known formats in a stable order and rejects anything else.
func normaliseFormats(in []string) ([]string, error) {
	seen := map[string]bool{}
	for _, f := range in {
		f = strings.ToLower(strings.TrimSpace(f))
		if f == "" {
			continue
		}
		if _, ok := imageFormatKeys[f]; !ok {
			return nil, apperr.Invalid("Supported image formats are JPEG, PNG and WebP.")
		}
		seen[f] = true
	}
	out := []string{}
	for _, f := range imageFormatOrder {
		if seen[f] {
			out = append(out, f)
		}
	}
	return out, nil
}

func parseFormats(csv string) ([]string, error) {
	var in []string
	for _, p := range strings.Split(csv, ",") {
		in = append(in, p)
	}
	return normaliseFormats(in)
}

// allowsImage says whether an upload's detected MIME type is currently enabled.
func allowsImage(formats []string, contentType string) bool {
	for _, f := range formats {
		if imageFormatKeys[f] == contentType {
			return true
		}
	}
	return false
}

// RecordCleanup stores when the retention pass last ran and what it removed.
func (s *SettingsService) RecordCleanup(ctx context.Context, r models.CleanupReport) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.repo.Set(ctx, map[string]string{
		settingCleanupLastRun:    r.StartedAt.UTC().Format(time.RFC3339),
		settingCleanupLastReport: string(body),
	})
}

// LastCleanup returns the stored report, if the cleanup ever ran.
func (s *SettingsService) LastCleanup(ctx context.Context) (*time.Time, *models.CleanupReport, error) {
	m, err := s.repo.All(ctx)
	if err != nil {
		return nil, nil, err
	}
	var at *time.Time
	if raw := m[settingCleanupLastRun]; raw != "" {
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			at = &t
		}
	}
	var report *models.CleanupReport
	if raw := m[settingCleanupLastReport]; raw != "" {
		var r models.CleanupReport
		if err := json.Unmarshal([]byte(raw), &r); err == nil {
			report = &r
		}
	}
	return at, report, nil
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
