package password_test

import (
	"errors"
	"strings"
	"testing"

	"cool-practice/backend/internal/password"

	"golang.org/x/crypto/bcrypt"
)

const plain = "Test-password-123!"

func TestHashAndMatches(t *testing.T) {
	hash, err := password.Hash(plain)
	if err != nil {
		t.Fatal(err)
	}
	if hash == plain || !strings.HasPrefix(hash, "$2a$10$") {
		t.Fatalf("hash = %q, want a bcrypt hash with default cost", hash)
	}
	if !password.Matches(hash, plain) {
		t.Error("the original password must match its hash")
	}
	if password.Matches(hash, plain+"x") {
		t.Error("a different password must not match the hash")
	}

	repeat, err := password.Hash(plain)
	if err != nil {
		t.Fatal(err)
	}
	if repeat == hash {
		t.Error("hashes of one password must differ: bcrypt adds a random salt")
	}
}

func TestHashPasswordLengthLimit(t *testing.T) {
	longest := strings.Repeat("я", 36) // 72 байта — предел bcrypt

	hash, err := password.Hash(longest)
	if err != nil {
		t.Fatalf("72 bytes: %v", err)
	}
	if !password.Matches(hash, longest) {
		t.Error("a 72-byte password must match its hash")
	}

	if _, err := password.Hash(longest + "я"); !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Errorf("74 bytes: error = %v, want bcrypt.ErrPasswordTooLong", err)
	}
}

func TestMatchesRejectsBrokenHash(t *testing.T) {
	if password.Matches("not-a-hash", plain) {
		t.Error("a broken hash must not match any password")
	}
}
