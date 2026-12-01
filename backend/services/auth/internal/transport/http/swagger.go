package http

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

//go:embed openapi.yaml
var openAPISpec []byte

// RegisterSwagger serves the browser client and its embedded API specification.
func RegisterSwagger(router *gin.Engine) {
	ui := ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("openapi.yaml"))
	router.GET("/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusTemporaryRedirect, "/swagger/")
	})
	router.GET("/swagger/*asset", func(c *gin.Context) {
		switch c.Param("asset") {
		case "/":
			c.Redirect(http.StatusTemporaryRedirect, "/swagger/index.html")
		case "/openapi.yaml":
			c.Data(http.StatusOK, "application/yaml", openAPISpec)
		default:
			ui(c)
		}
	})
}
