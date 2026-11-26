package http

import (
	"time"

	"github.com/gin-gonic/gin"
)

type AuthModule struct {
	Controller *controller
}

// REVIEW: RegisterRoutes точнее описывает добавление маршрутов в существующую группу.
func NewRoute(rg *gin.RouterGroup, jwtKey string, jwtTTL time.Duration) {
	h := WireInitHandler(jwtKey, jwtTTL)
	authGroup := rg.Group("/auth")
	authGroup.POST("/register", h.register)
	authGroup.POST("/login", h.login)
}
