package jwt

import "github.com/golang-jwt/jwt/v4"

// JWTClaims contains the user ID and standard token claims.
type JWTClaims struct {
	// ID is a pointer so verification can distinguish a missing ID from zero.
	ID *int
	jwt.RegisteredClaims
}
