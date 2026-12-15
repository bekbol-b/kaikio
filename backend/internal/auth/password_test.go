package auth

import (
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	const email = "aiza.nails@gmail.com"
	tests := []struct {
		password, want string
	}{
		{"nails-in-osh-2026", ""},
		{"Жаңы сырсөз 2026", ""},
		{"short", "password_short"},
		{"сырсөз7", "password_short"},   // 7 letters, 13 bytes
		{strings.Repeat("ab1", 24), ""}, // 72 bytes is the most bcrypt reads
		{strings.Repeat("ab1", 24) + "x", "password_long"},
		{strings.Repeat("ж", 37), "password_long"}, // 37 letters, 74 bytes
		{"password123", "password_common"},
		{"QWERTY123", "password_common"},
		{"йцукенгш", "password_common"},
		{"aaaaaaaaaa", "password_common"},
		{"12345678", "password_common"},
		{"987654321", "password_common"},
		{"abcdefghij", "password_common"},
		{email, "password_like_email"},
		{"Aiza.Nails1", "password_like_email"},
	}
	for _, tt := range tests {
		if got := ValidatePassword(tt.password, email); got != tt.want {
			t.Errorf("ValidatePassword(%q) = %q, want %q", tt.password, got, tt.want)
		}
	}
}

func TestShortEmailNameIsNotBanned(t *testing.T) {
	// "ai@…" would ban every password with "ai" in it.
	if got := ValidatePassword("main-street-77", "ai@example.com"); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestResetToken(t *testing.T) {
	token, hash := NewResetToken()
	if len(token) != 64 || HashResetToken(token) != hash || hash == token {
		t.Fatalf("token %q hash %q", token, hash)
	}
}
