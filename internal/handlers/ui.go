package handlers

import (
 "embed"
 "net/http"

 "github.com/gin-gonic/gin"
)

// The UI is embedded in the Go binary, so Docker needs no extra web server.
//go:embed web/index.html web/app.js
var webFiles embed.FS

func registerUI(r *gin.Engine) {
 serve := func(name, contentType string) gin.HandlerFunc {
  return func(c *gin.Context) {
   data, err := webFiles.ReadFile("web/" + name)
   if err != nil {
    c.Status(http.StatusInternalServerError)
    return
   }
   c.Header("Cache-Control", "no-store")
   c.Header("X-Content-Type-Options", "nosniff")
   c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
   c.Data(http.StatusOK, contentType, data)
  }
 }
 r.GET("/", serve("index.html", "text/html; charset=utf-8"))
 r.GET("/app.js", serve("app.js", "application/javascript; charset=utf-8"))
}
