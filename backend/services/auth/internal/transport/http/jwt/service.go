// Package jwt signs and verifies auth session tokens.
package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

const defaultTTL = 15 * time.Minute

type service struct {
	key string
	ttl time.Duration
}

// New creates a service that signs and verifies tokens with HS256.
func New(key string, options ...Option) Service {
	ret := &service{
		key: key,
		ttl: defaultTTL,
	}

	for _, f := range options {
		f(ret)
	}
	return ret
}

// Generate signs a token for id with the configured lifetime.
func (s *service) Generate(id int) (string, error) {
	claims := JWTClaims{
		ID: &id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(s.key))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// Parse verifies the algorithm, signature, and claims and returns the user ID.
// The token must contain an expiration and a nonnegative user ID.
func (s *service) Parse(raw string) (int, error) {
	var claims JWTClaims
	token, err := jwt.ParseWithClaims(raw, &claims, func(_ *jwt.Token) (any, error) {
		return []byte(s.key), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid || claims.ExpiresAt == nil || claims.ID == nil || *claims.ID < 0 {
		return 0, errors.New("invalid session token")
	}
	return *claims.ID, nil
}
