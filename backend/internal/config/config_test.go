package config

import "testing"

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{"10MB": 10 << 20, "512kb": 512 << 10, "2048": 2048} {
		if got, err := parseSize(in); err != nil || got != want {
			t.Errorf("%s: %d %v", in, got, err)
		}
	}
	if _, err := parseSize("abc"); err == nil {
		t.Error("expected error")
	}
}

func TestProductionRejectsExampleSecrets(t *testing.T) {
	c := &Config{AppEnv: "production", MySQLPassword: "x", SessionSecret: "change-me-at-least-32-random-characters", AdminPassword: "change-me-admin-password", PhotoRetentionHours: 24, ShareRetentionDays: 7, RoomExpirationMinutes: 60}
	if c.validate() == nil {
		t.Fatal("example secrets must be rejected in production")
	}
	c.AppEnv = "development"
	if err := c.validate(); err != nil {
		t.Fatalf("development should accept: %v", err)
	}
}
