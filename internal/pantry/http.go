package pantry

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
	g := rg.Group("/pantry")
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:id", h.GetByID)
	g.PATCH("/:id", h.Update)
	g.PATCH("/:id/adjust", h.Adjust)
	g.DELETE("/:id", h.Delete)
}

type createRequest struct {
	IngredienteID *int64  `json:"ingrediente_id"`
	Nombre        string  `json:"nombre" binding:"required"`
	Categoria     string  `json:"categoria"`
	Cantidad      float64 `json:"cantidad"`
	Unidad        string  `json:"unidad"`
	PuntoReorden  float64 `json:"punto_reorden"`
	Notas         string  `json:"notas"`
}

type updateRequest struct {
	IngredienteID      *int64   `json:"ingrediente_id"`
	ClearIngredienteID bool     `json:"clear_ingrediente_id"`
	Nombre             *string  `json:"nombre"`
	Categoria          *string  `json:"categoria"`
	Cantidad           *float64 `json:"cantidad"`
	Unidad             *string  `json:"unidad"`
	PuntoReorden       *float64 `json:"punto_reorden"`
	Notas              *string  `json:"notas"`
}

type adjustRequest struct {
	Delta float64 `json:"delta" binding:"required"`
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	var inStock *bool
	switch c.Query("in_stock") {
	case "true", "1":
		v := true
		inStock = &v
	case "false", "0":
		v := false
		inStock = &v
	}

	lowStock := c.Query("low_stock") == "true" || c.Query("low_stock") == "1"

	items, err := h.service.List(c.Request.Context(), ListParams{
		Categoria: c.Query("categoria"),
		InStock:   inStock,
		LowStock:  lowStock,
		Query:     c.Query("q"),
		Limit:     limit,
		Offset:    offset,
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta el campo 'nombre'"})
		return
	}

	item, err := h.service.Create(c.Request.Context(), CreateInput{
		IngredienteID: req.IngredienteID,
		Nombre:        req.Nombre,
		Categoria:     req.Categoria,
		Cantidad:      req.Cantidad,
		Unidad:        req.Unidad,
		PuntoReorden:  req.PuntoReorden,
		Notas:         req.Notas,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	item, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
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

	item, err := h.service.Update(c.Request.Context(), id, UpdateInput{
		IngredienteID:      req.IngredienteID,
		ClearIngredienteID: req.ClearIngredienteID,
		Nombre:             req.Nombre,
		Categoria:          req.Categoria,
		Cantidad:           req.Cantidad,
		Unidad:             req.Unidad,
		PuntoReorden:       req.PuntoReorden,
		Notas:              req.Notas,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Adjust(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req adjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta el campo 'delta'"})
		return
	}

	item, err := h.service.Adjust(c.Request.Context(), id, req.Delta)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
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
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "error interno en pantry handler", err)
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
