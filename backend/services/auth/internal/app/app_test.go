package app

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

func TestSession(t *testing.T) {
	router := newRouter(config.Config{JWTSigningKey: "local-test-key", JWTTTL: time.Minute})
	for _, path := range []string{"/api/auth/register", "/api/auth/login"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"login":"demo","password":"local-test-password"}`))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusAccepted || res.Header().Get("JWT") == "" {
			t.Fatalf("%s returned %d, want 202 and JWT", path, res.Code)
		}
		if path == "/api/auth/login" {
			for _, tc := range []struct {
				header string
				status int
				body   string
			}{
				{"Bearer " + res.Header().Get("JWT"), http.StatusOK, `{"id":0}`},
				{"", http.StatusUnauthorized, `{"msg":"unauthorized"}`},
				{"Bearer invalid", http.StatusUnauthorized, `{"msg":"unauthorized"}`},
			} {
				req := httptest.NewRequest(http.MethodGet, "/api/auth/session", nil)
				if tc.header != "" {
					req.Header.Set("Authorization", tc.header)
				}
				got := httptest.NewRecorder()
				router.ServeHTTP(got, req)
				if got.Code != tc.status || got.Body.String() != tc.body {
					t.Errorf("session returned %d %q, want %d %q", got.Code, got.Body.String(), tc.status, tc.body)
				}
				if tc.status == http.StatusUnauthorized && got.Header().Get("WWW-Authenticate") != "Bearer" {
					t.Error("unauthorized response missing Bearer challenge")
				}
			}
		}
	}
}
