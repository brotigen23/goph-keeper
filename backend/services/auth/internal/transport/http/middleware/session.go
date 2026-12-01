// Package middleware contains HTTP middleware specific to auth.
package middleware

import (
	"net/http"
	"strings"

	"github.com/brotigen23/goph-keeper/auth/internal/transport/http/jwt"
	"github.com/gin-gonic/gin"
)

const sessionUserID = "auth.sessionUserID"

// RequireSession verifies a Bearer token before passing its user ID to the next handler.
func RequireSession(tokens jwt.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		headers := ctx.Request.Header.Values("Authorization")
		if len(headers) == 1 {
			fields := strings.Fields(headers[0])
			if len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
				if id, err := tokens.Parse(fields[1]); err == nil {
					ctx.Set(sessionUserID, id)
					ctx.Next()
					return
				}
			}
		}
		ctx.Header("WWW-Authenticate", "Bearer")
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
	}
}

// SessionUserID returns the user ID in a context authenticated by RequireSession.
func SessionUserID(ctx *gin.Context) int {
	return ctx.GetInt(sessionUserID)
}
