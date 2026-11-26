// Package crypt provides bcrypt password hashing and verification.
package crypt

import "golang.org/x/crypto/bcrypt"

// HashPassword returns a bcrypt hash using the default cost.
// Passwords longer than 72 bytes are rejected.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPasswordHash returns nil if the password matches the encoded bcrypt hash.
// It returns an error for a mismatch or an invalid hash.
func CheckPasswordHash(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
