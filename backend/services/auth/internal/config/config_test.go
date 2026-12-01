package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadDecodesJWTSigningKey(t *testing.T) {
	key := strings.Repeat("k", 32)
	t.Setenv("GOPH_KEEPER_JWT_KEY", base64.StdEncoding.EncodeToString([]byte(key)))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTSigningKey != key {
		t.Error("signing key does not match the decoded configuration")
	}
}

func TestLoadFallsBackToDotenv(t *testing.T) {
	const keyEnv = "GOPH_KEEPER_JWT_KEY"
	fileKey := strings.Repeat("f", 32)
	path := filepath.Join(t.TempDir(), ".env")
	contents := "# Local configuration\n" + keyEnv + "='" + base64.StdEncoding.EncodeToString([]byte(fileKey)) + "'\n"
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPH_KEEPER_ENV_FILE", path)
	t.Setenv(keyEnv, "")
	if err := os.Unsetenv(keyEnv); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil || cfg.JWTSigningKey != fileKey {
		t.Fatalf("Load did not use the dotenv key: %v", err)
	}

	envKey := strings.Repeat("e", 32)
	t.Setenv(keyEnv, base64.StdEncoding.EncodeToString([]byte(envKey)))
	cfg, err = Load()
	if err != nil || cfg.JWTSigningKey != envKey {
		t.Fatalf("Load did not prefer the environment key: %v", err)
	}
}

func TestLoadRuntimeSettings(t *testing.T) {
	t.Setenv("GOPH_KEEPER_JWT_KEY", base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	for _, name := range []string{"GOPH_KEEPER_HTTP_ADDR", "GOPH_KEEPER_JWT_TTL", "GIN_MODE"} {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(t.TempDir(), ".env")
	t.Setenv("GOPH_KEEPER_ENV_FILE", path)
	cfg, err := Load()
	if err != nil || cfg.HTTPAddr != ":8080" || cfg.JWTTTL != 15*time.Minute || cfg.GinMode != "debug" {
		t.Fatalf("unexpected defaults: %v", err)
	}
	if err := os.WriteFile(path, []byte("GOPH_KEEPER_HTTP_ADDR=:9090\nGOPH_KEEPER_JWT_TTL=45m\nGIN_MODE=release\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load()
	if err != nil || cfg.HTTPAddr != ":9090" || cfg.JWTTTL != 45*time.Minute || cfg.GinMode != "release" {
		t.Fatalf("unexpected dotenv settings: %v", err)
	}
	t.Setenv("GOPH_KEEPER_HTTP_ADDR", ":9091")
	cfg, err = Load()
	if err != nil || cfg.HTTPAddr != ":9091" {
		t.Fatalf("environment override failed: %v", err)
	}
	for _, tc := range []struct{ name, value string }{
		{"GOPH_KEEPER_HTTP_ADDR", ":70000"},
		{"GOPH_KEEPER_JWT_TTL", "0s"},
		{"GIN_MODE", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.name, tc.value)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tc.name) {
				t.Errorf("expected validation error for %s, got %v", tc.name, err)
			}
		})
	}
	const privateText = "private-file-content"
	if err := os.WriteFile(path, []byte("BAD!"+privateText+"=value\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || strings.Contains(err.Error(), privateText) {
		t.Fatal("expected a parse failure without file contents")
	}
}
