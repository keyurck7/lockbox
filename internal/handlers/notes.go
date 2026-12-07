package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/keyurck7/lockbox/internal/models"
	"github.com/keyurck7/lockbox/internal/repository"
)

type Notes struct{ store repository.Store }

func (h Notes) routes(g *gin.RouterGroup) {
	g.POST("", h.create)
	g.GET("", h.list)
	g.GET("/:id", h.get)
	g.PUT("/:id", h.update)
	g.DELETE("/:id", h.delete)
}

func noteID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(c, 400, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func input(c *gin.Context) (*models.NoteInput, bool) {
	var in *models.NoteInput
	if !decodeJSON(c, &in) {
		return nil, false
	}
	if in == nil {
		fail(c, 400, "note must be a JSON object")
		return nil, false
	}
	if err := in.Validate(); err != nil {
		fail(c, 400, err.Error())
		return nil, false
	}
	return in, true
}

func (h Notes) create(c *gin.Context) {
	in, ok := input(c)
	if !ok {
		return
	}
	n, err := h.store.Create(c.Request.Context(), subject(c), *in)
	if err == nil {
		c.Header("Location", "/notes/"+strconv.FormatInt(n.ID, 10))
	}
	respond(c, 201, n, err)
}

func (h Notes) list(c *gin.Context) {
	n, err := h.store.List(c.Request.Context(), subject(c))
	respond(c, 200, n, err)
}

func (h Notes) get(c *gin.Context) {
	id, ok := noteID(c)
	if !ok {
		return
	}
	n, err := h.store.Get(c.Request.Context(), subject(c), id)
	respond(c, 200, n, err)
}

func (h Notes) update(c *gin.Context) {
	id, ok := noteID(c)
	if !ok {
		return
	}
	in, ok := input(c)
	if !ok {
		return
	}
	n, err := h.store.Update(c.Request.Context(), subject(c), id, *in)
	respond(c, 200, n, err)
}

func (h Notes) delete(c *gin.Context) {
	id, ok := noteID(c)
	if !ok {
		return
	}
	respond(c, 204, nil, h.store.Delete(c.Request.Context(), subject(c), id))
}
