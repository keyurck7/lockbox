package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keyurck7/lockbox/internal/middleware"
	"github.com/keyurck7/lockbox/internal/repository"
)

// Router wires the reusable HTTP infrastructure to each resource.
func Router(store repository.Store, secret []byte) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	_ = r.SetTrustedProxies(nil)
	registerUI(r)
	registerSession(r, secret)
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// Add new resources here; they share authentication and request timeouts.
	protected := r.Group("/", middleware.Auth(secret), timeout)
	Notes{store: store}.routes(protected.Group("/notes"))
	return r
}

func timeout(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Next()
}

func fail(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{"error": message})
}

// A single strict JSON decoder prevents unknown fields and extra JSON values.
func decodeJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128*1024)
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		fail(c, 400, "invalid JSON body")
		return false
	}
	if err := d.Decode(new(any)); err != io.EOF {
		fail(c, 400, "body must contain one JSON value")
		return false
	}
	return true
}

func respond(c *gin.Context, code int, data any, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		fail(c, 404, "note not found")
	case err != nil:
		log.Printf("database operation failed: %v", err)
		fail(c, 500, "internal server error")
	case code == http.StatusNoContent:
		c.Status(code)
	default:
		c.JSON(code, data)
	}
}

func subject(c *gin.Context) string { return c.GetString(middleware.SubjectKey) }
