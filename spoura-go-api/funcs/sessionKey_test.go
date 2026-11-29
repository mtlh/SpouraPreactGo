package funcs

import (
	"bytes"
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

func TestDecryptSessionKeyRejectsEmpty(t *testing.T) {
	if _, err := DecryptSessionKey(""); err == nil {
		t.Fatal("expected an error for an empty session key")
	}
}

func TestSessionKeyFromPathDoesNotPanic(t *testing.T) {
	cases := [][]string{
		{},
		{""},
		{"", "api", "session"},
		{"", "api", "session", ""},
	}
	for _, parts := range cases {
		if _, err := SessionKeyFromPath(parts, 3); err == nil {
			t.Fatalf("expected an error for path parts %q", parts)
		}
	}
}

func TestSessionKeyRoundTrip(t *testing.T) {
	os.Setenv("SESSION_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	t.Cleanup(func() { os.Unsetenv("SESSION_KEY") })

	// Cover payloads that base64-pad with zero, one and two "=" characters.
	for _, length := range []int{1, 6, 10, 31, 32, 33, 64} {
		key, err := GenerateRandomString(length)
		if err != nil {
			t.Fatalf("length %d: generate failed: %v", length, err)
		}
		if len(key) != length {
			t.Fatalf("length %d: got key of %d chars", length, len(key))
		}

		encrypted, err := EncryptWithPrivateKey(key)
		if err != nil {
			t.Fatalf("length %d: encrypt failed: %v", length, err)
		}

		// Both the padded form and the padding-stripped form must decrypt.
		for _, candidate := range []string{encrypted, strings.TrimRight(encrypted, "=")} {
			got, err := DecryptSessionKey(candidate)
			if err != nil {
				t.Fatalf("length %d: decrypt failed for %q: %v", length, candidate, err)
			}
			if got != key {
				t.Fatalf("length %d: got %q, want %q", length, got, key)
			}
		}
	}
}

// TestSessionKeyProductionLength guards the case that used to break: a
// 32-character key produces a 60-byte AES-GCM blob, which is exactly 80 base64
// characters with no padding. The old heuristic appended a stray "=" here.
func TestSessionKeyProductionLength(t *testing.T) {
	os.Setenv("SESSION_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	t.Cleanup(func() { os.Unsetenv("SESSION_KEY") })

	key, err := GenerateRandomString(32)
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	encrypted, err := EncryptWithPrivateKey(key)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	if len(encrypted) != 80 {
		t.Fatalf("expected an 80-character payload, got %d", len(encrypted))
	}
	if strings.HasSuffix(encrypted, "=") {
		t.Fatalf("expected an unpadded payload, got %q", encrypted)
	}

	got, err := DecryptSessionKey(encrypted)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if got != key {
		t.Fatalf("got %q, want %q", got, key)
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("short"); err == nil {
		t.Error("expected short password to be rejected")
	}
	if err := ValidatePassword(string(bytes.Repeat([]byte("a"), 73))); err == nil {
		t.Error("expected password longer than 72 bytes to be rejected")
	}
	if err := ValidatePassword("longenough"); err != nil {
		t.Errorf("expected valid password to be accepted, got %v", err)
	}
}
