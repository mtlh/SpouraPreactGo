package funcs

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

var (
	// ErrMissingSessionKey is returned when a request does not include a session key.
	ErrMissingSessionKey = errors.New("session key missing from URL")
	// ErrInvalidSessionKey is returned when a session key cannot be decrypted.
	// The underlying crypto error is intentionally not exposed.
	ErrInvalidSessionKey = errors.New("invalid session key")
)

// DecryptSessionKey decrypts a session key supplied by a client.
// Base64 padding is often stripped when the key travels through a URL, so it is
// restored before decoding. The number of missing pad bytes must be computed
// from the input length: a payload whose length is already a multiple of four
// (for example a 60 byte AES-GCM blob) must not gain a stray "=". Errors are
// collapsed into ErrInvalidSessionKey to avoid leaking details about the server
// key or the encrypted payload.
func DecryptSessionKey(raw string) (string, error) {
	if raw == "" {
		return "", ErrMissingSessionKey
	}

	if remainder := len(raw) % 4; remainder != 0 {
		raw += strings.Repeat("=", 4-remainder)
	}

	key, err := DecryptWithPrivateKey(raw)
	if err != nil || key == "" {
		return "", ErrInvalidSessionKey
	}

	return key, nil
}

// SessionKeyFromPath extracts and decrypts a session key from the trailing
// segments of a URL path. It accepts the already-split path and the index at
// which the key starts, rejoining any "/" characters that were part of the
// base64 payload. Unlike indexing the path directly it never panics on short
// or empty paths.
func SessionKeyFromPath(parts []string, start int) (string, error) {
	if start < 0 || start >= len(parts) {
		return "", ErrMissingSessionKey
	}

	raw := strings.Join(parts[start:], "/")
	return DecryptSessionKey(raw)
}

// ValidatePassword enforces a minimum length and bcrypt's 72 byte limit.
// Passwords longer than 72 bytes would otherwise be silently truncated.
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("Password must be at least 8 characters.")
	}
	if len(password) > 72 {
		return errors.New("Password must be at most 72 characters.")
	}
	return nil
}

// SessionKeyHash returns a stable, non-reversible identifier for a decrypted
// session key. It can be stored in services that must not hold the raw key,
// such as payment metadata.
func SessionKeyHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
