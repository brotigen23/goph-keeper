package jwt

import (
	"testing"
	"time"

	jwt "github.com/golang-jwt/jwt/v4"
)

func TestParse(t *testing.T) {
	const key = "test-signing-key"
	service := New(key)
	raw, err := service.Generate(0)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := service.Parse(raw); err != nil || id != 0 {
		t.Fatalf("Parse = %d, %v, want ID 0", id, err)
	}

	future := time.Now().Add(time.Hour).Unix()
	for _, tc := range []struct {
		name   string
		method jwt.SigningMethod
		key    string
		claims jwt.MapClaims
	}{
		{"wrong key", jwt.SigningMethodHS256, "different-test-key", jwt.MapClaims{"ID": 0, "exp": future}},
		{"wrong algorithm", jwt.SigningMethodHS384, key, jwt.MapClaims{"ID": 0, "exp": future}},
		{"expired", jwt.SigningMethodHS256, key, jwt.MapClaims{"ID": 0, "exp": time.Now().Add(-time.Hour).Unix()}},
		{"missing expiry", jwt.SigningMethodHS256, key, jwt.MapClaims{"ID": 0}},
		{"missing ID", jwt.SigningMethodHS256, key, jwt.MapClaims{"exp": future}},
		{"negative ID", jwt.SigningMethodHS256, key, jwt.MapClaims{"ID": -1, "exp": future}},
		{"noninteger ID", jwt.SigningMethodHS256, key, jwt.MapClaims{"ID": 1.5, "exp": future}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := jwt.NewWithClaims(tc.method, tc.claims).SignedString([]byte(tc.key))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := service.Parse(raw); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}
