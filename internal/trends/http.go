package trends

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/trends")
	g.GET("/status", h.Status)
	g.POST("/sync", h.Sync)

	g.GET("/items", h.ListItems)
	g.PATCH("/items/:id", h.UpdateItem)
	g.POST("/items/:id/to-upcoming", h.ToUpcoming)

	g.GET("/sources", h.ListSources)
	g.POST("/sources", h.CreateSource)
	g.PATCH("/sources/:id", h.UpdateSource)
	g.DELETE("/sources/:id", h.DeleteSource)
}

func (h *Handler) Status(c *gin.Context) {
	st, err := h.service.Status(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}

func (h *Handler) Sync(c *gin.Context) {
	fuenteID, _ := strconv.ParseInt(c.DefaultQuery("fuente_id", "0"), 10, 64)

	if c.Query("wait") == "true" {
		res, err := h.service.Sync(c.Request.Context(), "manual", fuenteID)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, res)
		return
	}

	if err := h.service.TriggerAsync("manual", fuenteID); err != nil {
		handleError(c, err)
		return
	}
	st, err := h.service.Status(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, st)
}

func boolQuery(c *gin.Context, key string) *bool {
	switch c.Query(key) {
	case "true", "1":
		v := true
		return &v
	case "false", "0":
		v := false
		return &v
	}
	return nil
}

func (h *Handler) ListItems(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "60"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	fuenteID, _ := strconv.ParseInt(c.DefaultQuery("fuente_id", "0"), 10, 64)
	conReceta := boolQuery(c, "con_receta")

	items, hasMore, err := h.service.ListItems(c.Request.Context(), ListParams{
		Query:              c.Query("q"),
		Categoria:          c.Query("categoria"),
		Tipo:               c.Query("tipo"),
		FuenteID:           fuenteID,
		Guardado:           boolQuery(c, "guardado"),
		SoloConReceta:      conReceta != nil && *conReceta,
		IncluirDescartados: c.Query("incluir_descartados") == "true",
		Limit:              limit,
		Offset:             offset,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": items,
		"meta": gin.H{"limit": limit, "offset": offset, "has_more": hasMore},
	})
}

type updateItemRequest struct {
	Guardado   *bool `json:"guardado"`
	Descartado *bool `json:"descartado"`
}

func (h *Handler) UpdateItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req updateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}
	item, err := h.service.UpdateItem(c.Request.Context(), id, req.Guardado, req.Descartado)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) ToUpcoming(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	created, err := h.service.ToUpcoming(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) ListSources(c *gin.Context) {
	items, err := h.service.ListSources(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

type createSourceRequest struct {
	Nombre    string     `json:"nombre"`
	Tipo      SourceType `json:"tipo"`
	URL       string     `json:"url" binding:"required"`
	Categoria string     `json:"categoria"`
	Idioma    string     `json:"idioma"`
	Activa    *bool      `json:"activa"`
}

func (h *Handler) CreateSource(c *gin.Context) {
	var req createSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta el campo 'url'"})
		return
	}
	src, err := h.service.CreateSource(c.Request.Context(), CreateSourceInput{
		Nombre: req.Nombre, Tipo: req.Tipo, URL: req.URL,
		Categoria: req.Categoria, Idioma: req.Idioma, Activa: req.Activa,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, src)
}

type updateSourceRequest struct {
	Nombre    *string `json:"nombre"`
	Categoria *string `json:"categoria"`
	Idioma    *string `json:"idioma"`
	Activa    *bool   `json:"activa"`
}

func (h *Handler) UpdateSource(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req updateSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}
	src, err := h.service.UpdateSource(c.Request.Context(), id, UpdateSourceInput{
		Nombre: req.Nombre, Categoria: req.Categoria, Idioma: req.Idioma, Activa: req.Activa,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, src)
}

func (h *Handler) DeleteSource(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteSource(c.Request.Context(), id); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return 0, false
	}
	return id, true
}

func handleError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	msg := "error interno del servidor"
	switch {
	case errors.Is(err, ErrInvalidInput):
		status, msg = http.StatusBadRequest, err.Error()
	case errors.Is(err, ErrNotFound):
		status, msg = http.StatusNotFound, err.Error()
	case errors.Is(err, ErrAlreadyExists), errors.Is(err, ErrSyncRunning):
		status, msg = http.StatusConflict, err.Error()
	}
	level := slog.LevelWarn
	if status >= 500 {
		level = slog.LevelError
	}
	slog.Log(c.Request.Context(), level, "error en trends handler",
		"status", status, "method", c.Request.Method, "path", c.Request.URL.Path, "error", err)
	c.JSON(status, gin.H{"error": msg})
}
