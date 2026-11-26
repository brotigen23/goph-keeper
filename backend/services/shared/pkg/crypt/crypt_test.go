package crypt

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestCheckPasswordHash(t *testing.T) {
	const password = "test-password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckPasswordHash(password, hash); err != nil {
		t.Errorf("matching password rejected: %v", err)
	}
	if err := CheckPasswordHash("wrong-password", hash); !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		t.Errorf("wrong password: got %v, want mismatch error", err)
	}
	if err := CheckPasswordHash(password, "invalid hash"); err == nil {
		t.Error("malformed hash accepted")
	}
}

func TestHashPasswordRejectsOverlongPassword(t *testing.T) {
	hash, err := HashPassword(strings.Repeat("é", 36) + "x")
	if hash != "" || !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Errorf("expected an empty hash and ErrPasswordTooLong, got empty=%t, err=%v", hash == "", err)
	}
}
