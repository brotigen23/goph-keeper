package jwt

import (
	"time"
)

// Option configures a token service at construction time.
type Option func(*service)

// WithTTL sets the lifetime of newly issued tokens.
func WithTTL(ttl time.Duration) Option {
	return func(s *service) {
		s.ttl = ttl
	}
}
