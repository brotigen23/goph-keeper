package http

import (
	"time"

	"github.com/brotigen23/goph-keeper/auth/internal/transport/http/middleware"
	"github.com/gin-gonic/gin"
)

type AuthModule struct {
	Controller *controller
}

// REVIEW: RegisterRoutes точнее описывает добавление маршрутов в существующую группу.
func NewRoute(rg *gin.RouterGroup, jwtKey string, jwtTTL time.Duration) {
	h := WireInitHandler(jwtKey, jwtTTL)
	authGroup := rg.Group("/auth")
	// TODO: Ограничить частоту входа и регистрации.
	authGroup.POST("/register", h.register)
	authGroup.POST("/login", h.login)
	authGroup.GET("/session", middleware.RequireSession(h.jwtService), session)
	// TODO: После проверки JWT добавить серверное хранение, синхронизацию и CLI.
	// Шифровать данные, проверять владельца на каждой операции и тестировать изоляцию.
}
