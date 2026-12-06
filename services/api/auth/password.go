package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters follow OWASP's baseline (64 MiB, t=3, p=2).
const (
	argonMemory  uint32 = 64 * 1024
	argonTime    uint32 = 3
	argonThreads uint8  = 2
	argonKeyLen  uint32 = 32
	argonSaltLen        = 16

	// Parser safety bounds. Stored hashes are untrusted input: a corrupted or
	// tampered row must not be able to trigger a panic, unbounded CPU work or
	// an OOM allocation. These limits sit above today's parameters but low
	// enough to keep verification bounded.
	maxArgonMemory     uint32 = 256 * 1024 // 256 MiB, in KiB
	maxArgonIterations uint32 = 10
	maxPasswordHashLen        = 512
	maxArgonThreads    uint32 = 255
)

var errInvalidPasswordHash = errors.New("auth: invalid password hash")

// HashPassword returns a PHC-formatted Argon2id hash:
// $argon2id$v=19$m=65536,t=3,p=2$<salt>$<hash>
func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: generate salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// VerifyPassword reports whether password matches the PHC-formatted hash.
// Malformed hashes are a non-match, never an error the caller can act on.
func VerifyPassword(password, encoded string) bool {
	salt, want, memory, iterations, threads, err := decodePasswordHash(encoded)
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func decodePasswordHash(encoded string) (salt, key []byte, memory, iterations uint32, threads uint8, err error) {
	if len(encoded) == 0 || len(encoded) > maxPasswordHashLen {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}

	version, err := parsePHCParam(parts[2], "v=")
	if err != nil || version != uint64(argon2.Version) {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}

	params := strings.Split(parts[3], ",")
	if len(params) != 3 {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	m, err := parsePHCParam(params[0], "m=")
	if err != nil {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	t, err := parsePHCParam(params[1], "t=")
	if err != nil {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	p, err := parsePHCParam(params[2], "p=")
	if err != nil {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}

	// Belt-and-braces bounds: p=0 makes x/crypto panic, and unbounded m/t
	// let a corrupted row exhaust memory or CPU during verification.
	if p < 1 || p > uint64(maxArgonThreads) {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	if m < 1 || m > uint64(maxArgonMemory) {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	if t < 1 || t > uint64(maxArgonIterations) {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	memory, iterations, threads = uint32(m), uint32(t), uint8(p)

	// Check encoded sizes before decoding so an oversized field cannot force
	// a large allocation, then pin the exact salt/key lengths we accept.
	if len(parts[4]) != base64.RawStdEncoding.EncodedLen(argonSaltLen) ||
		len(parts[5]) != base64.RawStdEncoding.EncodedLen(int(argonKeyLen)) {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	if salt, err = base64.RawStdEncoding.DecodeString(parts[4]); err != nil {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	if key, err = base64.RawStdEncoding.DecodeString(parts[5]); err != nil {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	if len(salt) != argonSaltLen || len(key) != int(argonKeyLen) {
		return nil, nil, 0, 0, 0, errInvalidPasswordHash
	}
	return salt, key, memory, iterations, threads, nil
}

// parsePHCParam parses an exact "<prefix><unsigned decimal>" field; trailing
// junk is rejected rather than silently ignored by Sscanf-style parsing.
func parsePHCParam(field, prefix string) (uint64, error) {
	if !strings.HasPrefix(field, prefix) {
		return 0, errInvalidPasswordHash
	}
	value, err := strconv.ParseUint(strings.TrimPrefix(field, prefix), 10, 32)
	if err != nil {
		return 0, errInvalidPasswordHash
	}
	return value, nil
}

var (
	dummyHashOnce sync.Once
	dummyHash     string
)

// dummyPasswordHash returns a real Argon2id hash used to burn the same CPU
// cost when a login email does not exist, so response timing cannot be used
// to enumerate accounts.
func dummyPasswordHash() string {
	dummyHashOnce.Do(func() {
		h, err := HashPassword("paper2lab-timing-equalizer-password-1")
		if err != nil {
			panic(fmt.Sprintf("auth: build dummy password hash: %v", err))
		}
		dummyHash = h
	})
	return dummyHash
}
