package auth

import (
	"encoding/base64"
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

// phcParts returns the six $-separated fields of a valid hash so individual
// fields can be tampered with. Index: 0="", 1=algorithm, 2=version,
// 3=params, 4=salt, 5=key.
func phcParts(t *testing.T) []string {
	t.Helper()
	hash, err := HashPassword("correct-horse-battery-9")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		t.Fatalf("HashPassword returned %d PHC fields, want 6", len(parts))
	}
	return parts
}

func buildPHC(algorithm, version, params, salt, key string) string {
	return "$" + algorithm + "$" + version + "$" + params + "$" + salt + "$" + key
}

func TestDecodePasswordHashRejectsUnsafeParameters(t *testing.T) {
	parts := phcParts(t)
	validSalt := parts[4]
	validKey := parts[5]

	shortSalt := base64.RawStdEncoding.EncodeToString(make([]byte, 8))
	longSalt := base64.RawStdEncoding.EncodeToString(make([]byte, 24))
	shortKey := base64.RawStdEncoding.EncodeToString(make([]byte, 16))
	longKey := base64.RawStdEncoding.EncodeToString(make([]byte, 48))

	cases := []struct {
		name   string
		params string
		salt   string
		key    string
	}{
		{"zero parallelism", "m=65536,t=3,p=0", validSalt, validKey},
		{"excessive parallelism", "m=65536,t=3,p=256", validSalt, validKey},
		{"zero memory", "m=0,t=3,p=2", validSalt, validKey},
		{"excessive memory", "m=262145,t=3,p=2", validSalt, validKey},
		{"huge memory", "m=4294967295,t=3,p=2", validSalt, validKey},
		{"zero iterations", "m=65536,t=0,p=2", validSalt, validKey},
		{"excessive iterations", "m=65536,t=11,p=2", validSalt, validKey},
		{"huge iterations", "m=65536,t=4294967295,p=2", validSalt, validKey},
		{"short salt", "m=65536,t=3,p=2", shortSalt, validKey},
		{"long salt", "m=65536,t=3,p=2", longSalt, validKey},
		{"short key", "m=65536,t=3,p=2", validSalt, shortKey},
		{"long key", "m=65536,t=3,p=2", validSalt, longKey},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hash := buildPHC(parts[1], parts[2], tc.params, tc.salt, tc.key)
			if _, _, _, _, _, err := decodePasswordHash(hash); err == nil {
				t.Fatalf("decodePasswordHash accepted unsafe hash %q", hash)
			}
			if VerifyPassword("correct-horse-battery-9", hash) {
				t.Fatalf("VerifyPassword accepted unsafe hash %q", hash)
			}
		})
	}
}

func TestVerifyPasswordRejectsMalformedPHC(t *testing.T) {
	parts := phcParts(t)
	cases := map[string]string{
		"missing params":    buildPHC(parts[1], parts[2], "", parts[4], parts[5]),
		"missing salt":      buildPHC(parts[1], parts[2], parts[3], "", parts[5]),
		"missing key":       buildPHC(parts[1], parts[2], parts[3], parts[4], ""),
		"wrong algorithm":   buildPHC("argon2i", parts[2], parts[3], parts[4], parts[5]),
		"wrong version":     buildPHC(parts[1], "v=18", parts[3], parts[4], parts[5]),
		"leading junk":      "$junk$argon2id$v=19$m=65536,t=3,p=2$" + parts[4] + "$" + parts[5],
		"trailing junk":     buildPHC(parts[1], parts[2], "m=65536,t=3,p=2x", parts[4], parts[5]),
		"extra param":       buildPHC(parts[1], parts[2], "m=65536,t=3,p=2,x=1", parts[4], parts[5]),
		"reordered params":  buildPHC(parts[1], parts[2], "t=3,m=65536,p=2", parts[4], parts[5]),
		"missing param":     buildPHC(parts[1], parts[2], "m=65536,t=3", parts[4], parts[5]),
		"non-numeric param": buildPHC(parts[1], parts[2], "m=abc,t=3,p=2", parts[4], parts[5]),
		"negative param":    buildPHC(parts[1], parts[2], "m=-1,t=3,p=2", parts[4], parts[5]),
		"oversized hash":    strings.Repeat("a", maxPasswordHashLen+1),
		"empty string":      "",
		"only separators":   "$$$$$",
		"extra field":       buildPHC(parts[1], parts[2], parts[3], parts[4], parts[5]) + "$extra",
		"non-base64 salt":   buildPHC(parts[1], parts[2], parts[3], strings.Repeat("!", 22), parts[5]),
		"non-base64 key":    buildPHC(parts[1], parts[2], parts[3], parts[4], strings.Repeat("!", 43)),
	}
	for name, hash := range cases {
		t.Run(name, func(t *testing.T) {
			if VerifyPassword("anything", hash) {
				t.Fatalf("VerifyPassword accepted malformed hash %q", hash)
			}
		})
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
