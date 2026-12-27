package costing

import (
	"errors"
	"io"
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
	g := rg.Group("/costs")
	g.GET("/config", h.GetConfig)
	g.PUT("/config", h.SaveConfig)
	g.GET("/overview", h.Overview)
	g.POST("/recipes/:id/calculate", h.CalculateRecipe)
	g.POST("/modular/calculate", h.CalculateModular)
}

func (h *Handler) GetConfig(c *gin.Context) {
	cfg, err := h.service.GetConfig(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, cfg)
}

func (h *Handler) SaveConfig(c *gin.Context) {
	var cfg Config
	if err := c.ShouldBindJSON(&cfg); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON de configuración inválido"})
		return
	}
	saved, err := h.service.SaveConfig(c.Request.Context(), cfg)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, saved)
}

func (h *Handler) Overview(c *gin.Context) {
	ov, err := h.service.Overview(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, ov)
}

func (h *Handler) CalculateRecipe(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de receta inválido"})
		return
	}

	var input CalculateInput
	if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON de cálculo inválido"})
		return
	}

	res, err := h.service.CalculateRecipe(c.Request.Context(), id, input)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) CalculateModular(c *gin.Context) {
	var input ModularCalculateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON modular fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON de cálculo modular inválido"})
		return
	}
	res, err := h.service.CalculateModular(c.Request.Context(), input)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidMargins):
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "validación de costos fallida", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		logRequestError(c, slog.LevelWarn, http.StatusNotFound, "receta no encontrada", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "error interno en costing handler", err)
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
