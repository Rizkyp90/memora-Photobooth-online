// Package config loads and validates environment based configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const insecureSecretMarker = "change-me"

type Config struct {
	AppEnv string
	AppURL string
	Port   string

	MySQLHost     string
	MySQLPort     string
	MySQLDatabase string
	MySQLUser     string
	MySQLPassword string

	AdminUsername     string
	AdminPassword     string
	AdminPasswordHash string
	SessionSecret     string
	AdminSessionHours int

	PhotoStoragePath string
	AssetStoragePath string

	PhotoRetentionHours    int
	ShareRetentionDays     int
	RoomExpirationMinutes  int
	CleanupIntervalMinutes int
	MaxUploadBytes         int64

	TrustedProxies []string
}

func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

func Load() (*Config, error) {
	c := &Config{
		AppEnv:                 env("APP_ENV", "development"),
		AppURL:                 env("APP_URL", "http://localhost:3000"),
		Port:                   env("BACKEND_PORT", "8080"),
		MySQLHost:              env("MYSQL_HOST", "mysql"),
		MySQLPort:              env("MYSQL_PORT", "3306"),
		MySQLDatabase:          env("MYSQL_DATABASE", "memora"),
		MySQLUser:              env("MYSQL_USER", "memora"),
		MySQLPassword:          os.Getenv("MYSQL_PASSWORD"),
		AdminUsername:          env("ADMIN_USERNAME", "admin"),
		AdminPassword:          os.Getenv("ADMIN_PASSWORD"),
		AdminPasswordHash:      os.Getenv("ADMIN_PASSWORD_HASH"),
		SessionSecret:          os.Getenv("SESSION_SECRET"),
		AdminSessionHours:      envInt("ADMIN_SESSION_HOURS", 8),
		PhotoStoragePath:       env("PHOTO_STORAGE_PATH", "/data/photos"),
		AssetStoragePath:       env("ASSET_STORAGE_PATH", "/data/assets"),
		PhotoRetentionHours:    envInt("PHOTO_RETENTION_HOURS", 24),
		ShareRetentionDays:     envInt("SHARE_RETENTION_DAYS", 7),
		RoomExpirationMinutes:  envInt("ROOM_EXPIRATION_MINUTES", 60),
		CleanupIntervalMinutes: envInt("CLEANUP_INTERVAL_MINUTES", 60),
		TrustedProxies:         splitList(env("TRUSTED_PROXIES", "10.0.0.0/8,172.16.0.0/12,192.168.0.0/16")),
	}

	maxUpload, err := parseSize(env("MAX_UPLOAD_SIZE", "10MB"))
	if err != nil {
		return nil, fmt.Errorf("MAX_UPLOAD_SIZE: %w", err)
	}
	c.MaxUploadBytes = maxUpload

	return c, c.validate()
}

func (c *Config) validate() error {
	var errs []error
	if c.MySQLPassword == "" {
		errs = append(errs, errors.New("MYSQL_PASSWORD is required"))
	}
	if len(c.SessionSecret) < 32 {
		errs = append(errs, errors.New("SESSION_SECRET must be at least 32 characters"))
	}
	if c.AdminPassword == "" && c.AdminPasswordHash == "" {
		errs = append(errs, errors.New("ADMIN_PASSWORD or ADMIN_PASSWORD_HASH is required"))
	}
	if c.IsProduction() {
		if strings.Contains(c.SessionSecret, insecureSecretMarker) {
			errs = append(errs, errors.New("SESSION_SECRET still uses the example value"))
		}
		if c.AdminPasswordHash == "" && (len(c.AdminPassword) < 12 || strings.Contains(c.AdminPassword, insecureSecretMarker)) {
			errs = append(errs, errors.New("ADMIN_PASSWORD must be at least 12 characters and not the example value in production"))
		}
	}
	if c.PhotoRetentionHours < 1 || c.ShareRetentionDays < 1 || c.RoomExpirationMinutes < 5 {
		errs = append(errs, errors.New("retention values are too small"))
	}
	return errors.Join(errs...)
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseSize accepts plain bytes or a KB / MB suffix.
func parseSize(v string) (int64, error) {
	s := strings.ToUpper(strings.TrimSpace(v))
	mult := int64(1)
	switch {
	case strings.HasSuffix(s, "MB"):
		mult, s = 1024*1024, strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "KB"):
		mult, s = 1024, strings.TrimSuffix(s, "KB")
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid size %q", v)
	}
	return n * mult, nil
}
