package http

import (
	"net/http"

	"github.com/brotigen23/goph-keeper/auth/internal/transport/http/middleware"
	"github.com/brotigen23/goph-keeper/auth/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

func session(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, response.Session{ID: middleware.SessionUserID(ctx)})
}
