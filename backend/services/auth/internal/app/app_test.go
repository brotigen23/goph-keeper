package app

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brotigen23/goph-keeper/auth/internal/config"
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

func TestSwaggerRoutes(t *testing.T) {
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/swagger", http.StatusTemporaryRedirect, ""},
		{"/swagger/", http.StatusTemporaryRedirect, ""},
		{"/swagger/index.html", http.StatusOK, "openapi.yaml"},
		{"/swagger/swagger-ui-bundle.js", http.StatusOK, "SwaggerUIBundle"},
		{"/swagger/openapi.yaml", http.StatusOK, "/api/auth/login:"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tc.path, nil)
			disabled := httptest.NewRecorder()
			newRouter(config.Config{}).ServeHTTP(disabled, request)
			if disabled.Code != http.StatusNotFound {
				t.Errorf("disabled status = %d, want 404", disabled.Code)
			}
			enabled := httptest.NewRecorder()
			newRouter(config.Config{SwaggerEnabled: true}).ServeHTTP(enabled, request)
			if enabled.Code != tc.status || !strings.Contains(enabled.Body.String(), tc.body) {
				t.Errorf("enabled status = %d, want %d with %q", enabled.Code, tc.status, tc.body)
			}
		})
	}
}
