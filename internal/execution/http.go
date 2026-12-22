package execution

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"DolceDelizia.RecipeBook/internal/recipe"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/recipes/:id/executions", h.Start)

	g := rg.Group("/executions")
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.PATCH("/:id", h.Finish)
}

type startRequest struct {
	TargetYield *float64 `json:"target_yield"`
	Factor      *float64 `json:"factor"`
	Notas       string   `json:"notas"`
}

type finishRequest struct {
	Estado          Status   `json:"estado" binding:"required"`
	RendimientoReal *float64 `json:"rendimiento_real"`
	Notas           *string  `json:"notas"`
}

func (h *Handler) Start(c *gin.Context) {
	recipeID, ok := parseID(c)
	if !ok {
		return
	}

	var req startRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}

	ex, err := h.service.Start(c.Request.Context(), StartInput{
		RecetaID:    recipeID,
		TargetYield: req.TargetYield,
		Factor:      req.Factor,
		Notas:       req.Notas,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, ex)
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	recetaID, _ := strconv.ParseInt(c.DefaultQuery("receta_id", "0"), 10, 64)
	estado := c.Query("estado")

	items, err := h.service.List(c.Request.Context(), ListParams{
		RecetaID: recetaID,
		Estado:   estado,
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	ex, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, ex)
}

func (h *Handler) Finish(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req finishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta 'estado'"})
		return
	}

	ex, err := h.service.Finish(c.Request.Context(), id, FinishInput{
		Estado:          req.Estado,
		RendimientoReal: req.RendimientoReal,
		Notas:           req.Notas,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, ex)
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
	case errors.Is(err, ErrInvalidInput), errors.Is(err, recipe.ErrInvalidInput):
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "validación fallida", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound), errors.Is(err, recipe.ErrNotFound):
		logRequestError(c, slog.LevelWarn, http.StatusNotFound, "recurso no encontrado", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalidStatus), errors.Is(err, recipe.ErrCycleDetected):
		logRequestError(c, slog.LevelWarn, http.StatusConflict, "conflicto de estado", err)
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "error interno en execution handler", err)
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
