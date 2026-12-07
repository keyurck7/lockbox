package handlers

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "log"
 "net/http"
 "strconv"
 "time"

 "github.com/gin-gonic/gin"
 "github.com/keyurck7/lockbox/internal/middleware"
 "github.com/keyurck7/lockbox/internal/models"
 "github.com/keyurck7/lockbox/internal/repository"
)

type Notes struct{ store repository.Store }

func Router(store repository.Store, secret []byte) *gin.Engine {
 r := gin.New()
 r.Use(gin.Logger(), gin.Recovery())
 _ = r.SetTrustedProxies(nil)
 r.Use(func(c *gin.Context) { c.Header("Cache-Control", "no-store"); c.Next() })
 registerUI(r)
 r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
 h := Notes{store: store}
 auth := middleware.Auth(secret)
 if accounts, ok := store.(repository.AccountStore); ok {
  h := Accounts{store: accounts}
  h.routes(r)
  auth = h.authOrJWT(secret)
 }
 g := r.Group("/notes", auth)
 g.POST("", h.create)
 g.GET("", h.list)
 g.GET("/:id", h.get)
 g.PUT("/:id", h.update)
 g.DELETE("/:id", h.delete)
 return r
}

func fail(c *gin.Context, code int, message string) { c.JSON(code, gin.H{"error": message}) }
func storeError(c *gin.Context, err error) {
 if errors.Is(err, repository.ErrNotFound) {
  fail(c, 404, "note not found")
  return
 }
 log.Printf("database operation failed: %v", err)
 fail(c, 500, "internal server error")
}
func subject(c *gin.Context) string { return c.GetString(middleware.SubjectKey) }
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
 return context.WithTimeout(c.Request.Context(), 5*time.Second)
}
func noteID(c *gin.Context) (int64, bool) {
 id, err := strconv.ParseInt(c.Param("id"), 10, 64)
 if err != nil || id <= 0 {
  fail(c, 400, "id must be a positive integer")
  return 0, false
 }
 return id, true
}
func input(c *gin.Context) (models.NoteInput, bool) {
 var in models.NoteInput
 c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128*1024)
 d := json.NewDecoder(c.Request.Body)
 d.DisallowUnknownFields()
 var payload *models.NoteInput
 if err := d.Decode(&payload); err != nil || payload == nil {
  fail(c, 400, "invalid JSON body; use title and content")
  return in, false
 }
 if err := d.Decode(new(any)); err != io.EOF {
  fail(c, 400, "body must contain one JSON object")
  return in, false
 }
 in = *payload
 if err := in.Validate(); err != nil {
  fail(c, 400, err.Error())
  return in, false
 }
 return in, true
}
func (h Notes) create(c *gin.Context) {
 in, ok := input(c)
 if !ok { return }
 ctx, cancel := requestContext(c)
 defer cancel()
 n, err := h.store.Create(ctx, subject(c), in)
 if err != nil { storeError(c, err); return }
 c.Header("Location", "/notes/"+strconv.FormatInt(n.ID, 10))
 c.JSON(201, n)
}
func (h Notes) list(c *gin.Context) {
 ctx, cancel := requestContext(c)
 defer cancel()
 notes, err := h.store.List(ctx, subject(c))
 if err != nil { storeError(c, err); return }
 c.JSON(200, notes)
}
func (h Notes) get(c *gin.Context) {
 id, ok := noteID(c)
 if !ok { return }
 ctx, cancel := requestContext(c)
 defer cancel()
 n, err := h.store.Get(ctx, subject(c), id)
 if err != nil { storeError(c, err); return }
 c.JSON(200, n)
}
func (h Notes) update(c *gin.Context) {
 id, ok := noteID(c)
 if !ok { return }
 in, ok := input(c)
 if !ok { return }
 ctx, cancel := requestContext(c)
 defer cancel()
 n, err := h.store.Update(ctx, subject(c), id, in)
 if err != nil { storeError(c, err); return }
 c.JSON(200, n)
}
func (h Notes) delete(c *gin.Context) {
 id, ok := noteID(c)
 if !ok { return }
 ctx, cancel := requestContext(c)
 defer cancel()
 if err := h.store.Delete(ctx, subject(c), id); err != nil { storeError(c, err); return }
 c.Status(204)
}
