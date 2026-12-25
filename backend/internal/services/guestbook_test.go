package services

import (
	"strings"
	"testing"

	"memora/backend/internal/models"
)

func TestValidateEntry(t *testing.T) {
	cases := []struct {
		label     string
		in        models.GuestbookPost
		anonymous bool
		name, msg string
		ok        bool
	}{
		{"plain", models.GuestbookPost{Name: " Ana ", Message: " Lovely! "}, true, "Ana", "Lovely!", true},
		{"anonymous allowed", models.GuestbookPost{Message: "hi"}, true, "Anonymous", "hi", true},
		{"anonymous refused", models.GuestbookPost{Message: "hi"}, false, "", "", false},
		{"empty message", models.GuestbookPost{Name: "A", Message: " \n "}, true, "", "", false},
		{"long name", models.GuestbookPost{Name: strings.Repeat("a", 41), Message: "x"}, true, "", "", false},
		{"long message", models.GuestbookPost{Message: strings.Repeat("é", 501)}, true, "", "", false},
		{"500 characters fit", models.GuestbookPost{Message: strings.Repeat("é", 500)}, true, "Anonymous", strings.Repeat("é", 500), true},
		{"link", models.GuestbookPost{Message: "see HTTPS://x.test"}, true, "", "", false},
		{"link in name", models.GuestbookPost{Name: "www.spam.test", Message: "x"}, true, "", "", false},
		{"honeypot", models.GuestbookPost{Message: "x", Website: "a"}, true, "", "", false},
		{"control characters", models.GuestbookPost{Name: "A\x00\nB", Message: "a\r\n\n\n\nb\x07c"}, true, "A B", "a\n\nb c", true},
	}
	for _, c := range cases {
		name, msg, err := validateEntry(c.in, c.anonymous)
		if (err == nil) != c.ok {
			t.Errorf("%s: error = %v", c.label, err)
			continue
		}
		if c.ok && (name != c.name || msg != c.msg) {
			t.Errorf("%s: got %q %q", c.label, name, msg)
		}
	}
}
