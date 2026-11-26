// Package middleware provides Gin handlers for request logging and error responses.
package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

// ErrorHandler maps the last error recorded during a request to a JSON response
// if the response has not been committed. It logs request metadata and the HTTP
// status without including the error text, which may contain request data.
func ErrorHandler(
	logger *slog.Logger,
	// REVIEW: mapError точнее описывает назначение аргумента.
	fMapper func(error) (int, any),
) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
		if len(ctx.Errors) == 0 {
			return
		}
		if !ctx.Writer.Written() {
			code, body := fMapper(ctx.Errors.Last().Err)
			ctx.JSON(code, body)
		}
		// REVIEW: Уровень Error общий для 4xx и 5xx. Разделить ожидаемые отказы и сбои сервера.
		logger.Error(
			"error",
			"method", ctx.Request.Method,
			"path", ctx.FullPath(),
			"status", ctx.Writer.Status(),
		)
	}
}
