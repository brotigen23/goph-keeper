package app

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestRunRejectsInvalidJWTSigningKey(t *testing.T) {
	for _, value := range []string{"", "invalid-config-value", base64.StdEncoding.EncodeToString([]byte("too short"))} {
		t.Setenv("GOPH_KEEPER_JWT_KEY", value)
		err := Run()
		if err == nil || !strings.Contains(err.Error(), "GOPH_KEEPER_JWT_KEY") {
			t.Fatalf("Run returned %v, want signing key configuration error", err)
		}
		if value != "" && strings.Contains(err.Error(), value) {
			t.Fatal("configuration error exposes key material")
		}
	}
}
