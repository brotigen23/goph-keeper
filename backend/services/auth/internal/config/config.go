// Package config loads and validates the auth service's startup configuration.
package config

import (
	"encoding/base64"
	"errors"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config contains the validated settings needed to start the auth service.
type Config struct {
	// JWTSigningKey contains the decoded bytes used to sign JWTs.
	JWTSigningKey string
	// HTTPAddr is the address on which the server listens.
	HTTPAddr string
	// JWTTTL is the lifetime of newly issued tokens.
	JWTTTL time.Duration
	// GinMode controls Gin's operating mode.
	GinMode string
	// SwaggerEnabled exposes the Swagger UI and OpenAPI document.
	SwaggerEnabled bool
}

// Load reads the auth service configuration from the environment and an optional .env file.
// Environment variables take precedence. GOPH_KEEPER_ENV_FILE overrides the file path.
// GOPH_KEEPER_JWT_KEY must encode at least 32 bytes in standard Base64.
func Load() (Config, error) {
	path := os.Getenv("GOPH_KEEPER_ENV_FILE")
	if path == "" {
		path = ".env"
	}
	values, err := godotenv.Read(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		// The parser's error can include file contents.
		return Config{}, errors.New("could not read or parse the dotenv configuration file")
	}
	lookup := func(name, fallback string) string {
		if value, ok := os.LookupEnv(name); ok {
			return value
		}
		if value, ok := values[name]; ok {
			return value
		}
		return fallback
	}

	key, err := base64.StdEncoding.DecodeString(lookup("GOPH_KEEPER_JWT_KEY", ""))
	if err != nil || len(key) < 32 {
		return Config{}, errors.New("GOPH_KEEPER_JWT_KEY must be a base64-encoded signing key of at least 32 bytes")
	}
	addr := lookup("GOPH_KEEPER_HTTP_ADDR", ":8080")
	_, port, splitErr := net.SplitHostPort(addr)
	portNumber, portErr := strconv.ParseUint(port, 10, 16)
	if splitErr != nil || portErr != nil || portNumber == 0 {
		return Config{}, errors.New("GOPH_KEEPER_HTTP_ADDR must be a host:port address with a port from 1 to 65535")
	}
	ttl, err := time.ParseDuration(lookup("GOPH_KEEPER_JWT_TTL", "100h"))
	if err != nil || ttl <= 0 {
		return Config{}, errors.New("GOPH_KEEPER_JWT_TTL must be a positive Go duration")
	}
	mode := lookup("GIN_MODE", "debug")
	switch mode {
	case "debug", "release", "test":
	default:
		return Config{}, errors.New("GIN_MODE must be debug, release or test")
	}
	swaggerEnabled, err := strconv.ParseBool(lookup("GOPH_KEEPER_SWAGGER_ENABLED", "false"))
	if err != nil {
		return Config{}, errors.New("GOPH_KEEPER_SWAGGER_ENABLED must be a boolean")
	}
	return Config{
		JWTSigningKey: string(key), HTTPAddr: addr, JWTTTL: ttl, GinMode: mode,
		SwaggerEnabled: swaggerEnabled,
	}, nil
}
