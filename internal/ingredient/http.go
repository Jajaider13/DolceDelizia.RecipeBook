package ingredient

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
	g := rg.Group("/ingredients")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/:id/price-history", h.PriceHistory)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

type createRequest struct {
	Nombre                string  `json:"nombre" binding:"required"`
	UnidadBase            string  `json:"unidad_base"`
	Tipo                  string  `json:"tipo"`
	PrecioCompra          float64 `json:"precio_compra"`
	CantidadCompra        float64 `json:"cantidad_compra"`
	UnidadCompra          string  `json:"unidad_compra"`
	MermaPct              float64 `json:"merma_pct"`
	CostoUnitarioEstimado float64 `json:"costo_unitario_estimado"`
	Proveedor             string  `json:"proveedor"`
	PrecioNotas           string  `json:"precio_notas"`
}

func (r createRequest) toInput() CreateInput {
	return CreateInput{
		Nombre:                r.Nombre,
		UnidadBase:            r.UnidadBase,
		Tipo:                  r.Tipo,
		PrecioCompra:          r.PrecioCompra,
		CantidadCompra:        r.CantidadCompra,
		UnidadCompra:          r.UnidadCompra,
		MermaPct:              r.MermaPct,
		CostoUnitarioEstimado: r.CostoUnitarioEstimado,
		Proveedor:             r.Proveedor,
		PrecioNotas:           r.PrecioNotas,
	}
}

type updateRequest struct {
	Nombre                *string  `json:"nombre"`
	UnidadBase            *string  `json:"unidad_base"`
	Tipo                  *string  `json:"tipo"`
	PrecioCompra          *float64 `json:"precio_compra"`
	CantidadCompra        *float64 `json:"cantidad_compra"`
	UnidadCompra          *string  `json:"unidad_compra"`
	MermaPct              *float64 `json:"merma_pct"`
	CostoUnitarioEstimado *float64 `json:"costo_unitario_estimado"`
	Proveedor             *string  `json:"proveedor"`
	PrecioNotas           *string  `json:"precio_notas"`
}

func (r updateRequest) toInput() UpdateInput {
	return UpdateInput{
		Nombre:                r.Nombre,
		UnidadBase:            r.UnidadBase,
		Tipo:                  r.Tipo,
		PrecioCompra:          r.PrecioCompra,
		CantidadCompra:        r.CantidadCompra,
		UnidadCompra:          r.UnidadCompra,
		MermaPct:              r.MermaPct,
		CostoUnitarioEstimado: r.CostoUnitarioEstimado,
		Proveedor:             r.Proveedor,
		PrecioNotas:           r.PrecioNotas,
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta el campo 'nombre'"})
		return
	}

	ing, err := h.service.Create(c.Request.Context(), req.toInput())
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, ing)
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	items, err := h.service.List(c.Request.Context(), PaginateParams{
		Limit:  limit,
		Offset: offset,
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

	ing, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, ing)
}

func (h *Handler) PriceHistory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	entries, err := h.service.ListPriceHistory(c.Request.Context(), id, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": entries})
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

	ing, err := h.service.Update(c.Request.Context(), id, req.toInput())
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, ing)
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
	case errors.Is(err, ErrInvalidInput):
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "validación fallida", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		logRequestError(c, slog.LevelWarn, http.StatusNotFound, "recurso no encontrado", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrAlreadyExists), errors.Is(err, ErrInUse):
		logRequestError(c, slog.LevelWarn, http.StatusConflict, "conflicto de dominio", err)
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "error interno en ingredient handler", err)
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
