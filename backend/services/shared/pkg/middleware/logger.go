package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger logs the method, route pattern, status, and elapsed time
// after the remaining handlers finish.
func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info(
			"request",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", c.Writer.Status(),
			"took", time.Since(start),
		)
	}
}

// REVIEW: В репозитории нет вызовов. При совместном подключении дублирует запись ErrorHandler.
// ErrorLogger logs the route pattern when a handler records an error.
func ErrorLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			logger.Error(
				"error",
				"path", c.FullPath(),
			)
		}
	}
}
