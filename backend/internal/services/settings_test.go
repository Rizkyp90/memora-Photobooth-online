package services

import (
	"strings"
	"testing"

	"memora/backend/internal/models"
)

func ptrInt(v int) *int               { return &v }
func ptrStr(v string) *string         { return &v }
func ptrBool(v bool) *bool            { return &v }
func ptrFormats(v []string) *[]string { return &v }

func TestValidateSettingsBounds(t *testing.T) {
	bad := []models.AdminSettingsInput{
		{PhotoRetentionHours: ptrInt(0)},
		{PhotoRetentionHours: ptrInt(721)},
		{ShareRetentionDays: ptrInt(0)},
		{RoomExpirationMinutes: ptrInt(4)},
		{MaxRoomCapacity: ptrInt(1)},
		{MaxRoomCapacity: ptrInt(9)},
		{MaxUploadBytes: func() *int64 { v := int64(1024); return &v }()},
		{AllowedImageFormats: ptrFormats([]string{})},
		{AllowedImageFormats: ptrFormats([]string{"gif"})},
		{DefaultShareVisibility: ptrStr("friends")},
		{AppName: ptrStr("   ")},
	}
	for i, in := range bad {
		if _, err := validateSettings(in); err == nil {
			t.Errorf("input %d was accepted: %+v", i, in)
		}
	}
}

func TestValidateSettingsStoresNormalisedValues(t *testing.T) {
	got, err := validateSettings(models.AdminSettingsInput{
		AppName:                ptrStr("  My  Booth "),
		Tagline:                ptrStr("Smile"),
		PhotoRetentionHours:    ptrInt(48),
		ShareRetentionDays:     ptrInt(10),
		RoomExpirationMinutes:  ptrInt(30),
		MaxRoomCapacity:        ptrInt(8),
		MaxUploadBytes:         func() *int64 { v := int64(5 * 1024 * 1024); return &v }(),
		AllowedImageFormats:    ptrFormats([]string{"webp", "PNG", "png"}),
		DefaultShareVisibility: ptrStr("private"),
		MaintenanceMode:        ptrBool(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		settingAppName:         "My Booth",
		settingTagline:         "Smile",
		settingPhotoRetention:  "48",
		settingShareRetention:  "10",
		settingRoomExpiration:  "30",
		settingMaxRoomCapacity: "8",
		settingMaxUploadBytes:  "5242880",
		settingAllowedFormats:  "png,webp",
		settingShareVisibility: "private",
		settingMaintenance:     "true",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestValidateSettingsIgnoresOmittedFields(t *testing.T) {
	got, err := validateSettings(models.AdminSettingsInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty input wrote %v", got)
	}
}

func TestAllowsImage(t *testing.T) {
	formats := []string{"jpeg", "png"}
	if !allowsImage(formats, "image/png") || allowsImage(formats, "image/webp") || allowsImage(formats, "image/gif") {
		t.Fatal("format check wrong")
	}
	if allowsImage(nil, "image/jpeg") {
		t.Fatal("empty format list allowed an upload")
	}
}

func TestParseFormats(t *testing.T) {
	got, err := parseFormats("webp,jpeg,png,jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "jpeg,png,webp" {
		t.Fatalf("got %v", got)
	}
	if _, err := parseFormats("jpeg,gif"); err == nil {
		t.Fatal("unknown format accepted")
	}
}
