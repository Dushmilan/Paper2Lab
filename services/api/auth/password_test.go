package auth

import (
	"strings"
	"testing"
)

func TestHashPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-9")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash %q is not argon2id PHC", hash)
	}
	if strings.Contains(hash, "correct-horse-battery-9") {
		t.Fatal("hash contains the plaintext password")
	}
	if !VerifyPassword("correct-horse-battery-9", hash) {
		t.Fatal("VerifyPassword = false for the correct password")
	}
	if VerifyPassword("wrong-password-9", hash) {
		t.Fatal("VerifyPassword = true for a wrong password")
	}
}

func TestHashPasswordUsesUniqueSalts(t *testing.T) {
	first, err := HashPassword("same-password-123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	second, err := HashPassword("same-password-123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if first == second {
		t.Fatal("two hashes for the same password are identical; salts are not random")
	}
}

func TestVerifyPasswordRejectsMalformedHashes(t *testing.T) {
	cases := []string{
		"",
		"not-a-hash",
		"$argon2i$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=0,t=3,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=65536,t=3,p=2$not-base64$also-not-base64",
	}
	for _, hash := range cases {
		if VerifyPassword("anything", hash) {
			t.Fatalf("VerifyPassword accepted malformed hash %q", hash)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"valid", "correct-horse-9", false},
		{"valid unicode", "pässwörd12345", false},
		{"too short", "short1", true},
		{"no digit", "onlylettershere", true},
		{"no letter", "123456789012", true},
		{"too long", strings.Repeat("a1", 65), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := validatePassword(tc.password)
			if tc.wantErr && msg == "" {
				t.Fatalf("validatePassword(%q) = ok, want error", tc.password)
			}
			if !tc.wantErr && msg != "" {
				t.Fatalf("validatePassword(%q) = %q, want ok", tc.password, msg)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	cases := []struct {
		email   string
		wantErr bool
	}{
		{"student@example.com", false},
		{"a.b+tag@sub.example.ac.uk", false},
		{"", true},
		{"not-an-email", true},
		{"Name <student@example.com>", true},
		{"student@", true},
	}
	for _, tc := range cases {
		msg := validateEmail(tc.email)
		if tc.wantErr && msg == "" {
			t.Fatalf("validateEmail(%q) = ok, want error", tc.email)
		}
		if !tc.wantErr && msg != "" {
			t.Fatalf("validateEmail(%q) = %q, want ok", tc.email, msg)
		}
	}
}
