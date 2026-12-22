package note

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
	g := rg.Group("/notes")
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:id", h.GetByID)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

type createRequest struct {
	Titulo    string `json:"titulo" binding:"required"`
	Contenido string `json:"contenido"`
	Etiqueta  string `json:"etiqueta"`
	RecetaID  *int64 `json:"receta_id"`
	Fijada    bool   `json:"fijada"`
}

type updateRequest struct {
	Titulo        *string `json:"titulo"`
	Contenido     *string `json:"contenido"`
	Etiqueta      *string `json:"etiqueta"`
	RecetaID      *int64  `json:"receta_id"`
	ClearRecetaID bool    `json:"clear_receta_id"`
	Fijada        *bool   `json:"fijada"`
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	recetaID, _ := strconv.ParseInt(c.DefaultQuery("receta_id", "0"), 10, 64)

	var fijada *bool
	switch c.Query("fijada") {
	case "true", "1":
		v := true
		fijada = &v
	case "false", "0":
		v := false
		fijada = &v
	}

	items, err := h.service.List(c.Request.Context(), ListParams{
		Etiqueta: c.Query("etiqueta"),
		Fijada:   fijada,
		RecetaID: recetaID,
		Query:    c.Query("q"),
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta el campo 'titulo'"})
		return
	}

	n, err := h.service.Create(c.Request.Context(), CreateInput{
		Titulo:    req.Titulo,
		Contenido: req.Contenido,
		Etiqueta:  req.Etiqueta,
		RecetaID:  req.RecetaID,
		Fijada:    req.Fijada,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, n)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	n, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, n)
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}

	n, err := h.service.Update(c.Request.Context(), id, UpdateInput{
		Titulo:        req.Titulo,
		Contenido:     req.Contenido,
		Etiqueta:      req.Etiqueta,
		RecetaID:      req.RecetaID,
		ClearRecetaID: req.ClearRecetaID,
		Fijada:        req.Fijada,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, n)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "id inválido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return 0, false
	}
	return id, true
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrDependency):
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "validación fallida", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		logRequestError(c, slog.LevelWarn, http.StatusNotFound, "recurso no encontrado", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "error interno en note handler", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}

func logRequestError(c *gin.Context, level slog.Level, status int, msg string, err error) {
	slog.Log(c.Request.Context(), level, msg,
		"status", status,
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"error", err,
	)
}
