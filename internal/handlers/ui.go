package handlers

import (
	_ "embed"

	"github.com/gin-gonic/gin"
)

//go:embed web/index.html
var indexHTML []byte

//go:embed web/app.js
var appJS []byte

func registerUI(r *gin.Engine) {
	serve := func(data []byte, contentType string) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Header("X-Content-Type-Options", "nosniff")
			c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
			c.Data(200, contentType, data)
		}
	}
	r.GET("/", serve(indexHTML, "text/html; charset=utf-8"))
	r.GET("/app.js", serve(appJS, "application/javascript; charset=utf-8"))
}
