package app

import (
	"log/slog"

	"github.com/brotigen23/goph-keeper/auth/internal/config"
	"github.com/brotigen23/goph-keeper/auth/internal/transport/http"
	"github.com/brotigen23/goph-keeper/shared/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	gin.SetMode(cfg.GinMode)
	// TODO: Настроить таймауты сервера и TLS либо документировать обязательный TLS-прокси.
	return newRouter(cfg).Run(cfg.HTTPAddr)
}

func newRouter(cfg config.Config) *gin.Engine {
	r := gin.New()
	r.Use(
		middleware.RequestLogger(slog.Default()),
		middleware.ErrorHandler(slog.Default(), http.MapError),
		gin.Recovery(),
	)
	api := r.Group("/api")
	http.NewRoute(api, cfg.JWTSigningKey, cfg.JWTTTL)
	if cfg.SwaggerEnabled {
		http.RegisterSwagger(r)
	}
	return r
}
