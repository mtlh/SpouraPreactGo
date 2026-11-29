package funcs

import (
	"bytes"
	"encoding/base64"
	"os"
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

	encrypted, err := EncryptWithPrivateKey("abc123")
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	got, err := SessionKeyFromPath([]string{"", "api", "session", encrypted}, 3)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if got != "abc123" {
		t.Fatalf("got %q, want %q", got, "abc123")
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
