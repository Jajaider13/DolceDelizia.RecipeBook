package order

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const maxImageBytes = 10 << 20 // 10 MB

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/orders")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/payments", h.AddPayment)
	g.DELETE("/:id/payments/:paymentId", h.DeletePayment)
	g.POST("/:id/items/:itemId/start-production", h.StartItemProduction)
	g.POST("/:id/image", h.UploadImage)
	g.DELETE("/:id/image", h.DeleteImage)
}

type createRequest struct {
	ClienteID        *int64       `json:"cliente_id"`
	ClienteNombre    string       `json:"cliente_nombre" binding:"required"`
	ClienteTelefono  string       `json:"cliente_telefono"`
	Estado           Status       `json:"estado"`
	FechaEntrega     string       `json:"fecha_entrega"`
	HoraEntrega      string       `json:"hora_entrega"`
	TipoEntrega      DeliveryType `json:"tipo_entrega"`
	DireccionEntrega string       `json:"direccion_entrega"`
	Tematica         string       `json:"tematica"`
	Dedicatoria      string       `json:"dedicatoria"`
	Notas            string       `json:"notas"`
	DescuentoCOP     float64      `json:"descuento_cop"`
	Items            []OrderItem  `json:"items" binding:"required"`
}

type updateRequest struct {
	ClienteID        *int64        `json:"cliente_id"`
	ClearClienteID   bool          `json:"clear_cliente_id"`
	ClienteNombre    *string       `json:"cliente_nombre"`
	ClienteTelefono  *string       `json:"cliente_telefono"`
	Estado           *Status       `json:"estado"`
	FechaEntrega     *string       `json:"fecha_entrega"`
	HoraEntrega      *string       `json:"hora_entrega"`
	TipoEntrega      *DeliveryType `json:"tipo_entrega"`
	DireccionEntrega *string       `json:"direccion_entrega"`
	Tematica         *string       `json:"tematica"`
	Dedicatoria      *string       `json:"dedicatoria"`
	Notas            *string       `json:"notas"`
	DescuentoCOP     *float64      `json:"descuento_cop"`
	Items            *[]OrderItem  `json:"items"`
}

type addPaymentRequest struct {
	MontoCOP   float64       `json:"monto_cop" binding:"required"`
	Metodo     PaymentMethod `json:"metodo"`
	Referencia string        `json:"referencia"`
	Notas      string        `json:"notas"`
}

func (h *Handler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o faltan 'cliente_nombre' / 'items'"})
		return
	}
	ord, err := h.service.Create(c.Request.Context(), CreateInput{
		ClienteID:        req.ClienteID,
		ClienteNombre:    req.ClienteNombre,
		ClienteTelefono:  req.ClienteTelefono,
		Estado:           req.Estado,
		FechaEntrega:     req.FechaEntrega,
		HoraEntrega:      req.HoraEntrega,
		TipoEntrega:      req.TipoEntrega,
		DireccionEntrega: req.DireccionEntrega,
		Tematica:         req.Tematica,
		Dedicatoria:      req.Dedicatoria,
		Notas:            req.Notas,
		DescuentoCOP:     req.DescuentoCOP,
		Items:            req.Items,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, ord)
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	clienteID, _ := strconv.ParseInt(c.Query("cliente_id"), 10, 64)
	items, err := h.service.List(c.Request.Context(), ListParams{
		Estado:    c.Query("estado"),
		ClienteID: clienteID,
		FromDate:  c.Query("from"),
		ToDate:   c.Query("to"),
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

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	ord, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, ord)
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}
	ord, err := h.service.Update(c.Request.Context(), id, UpdateInput{
		ClienteID:        req.ClienteID,
		ClearClienteID:   req.ClearClienteID,
		ClienteNombre:    req.ClienteNombre,
		ClienteTelefono:  req.ClienteTelefono,
		Estado:           req.Estado,
		FechaEntrega:     req.FechaEntrega,
		HoraEntrega:      req.HoraEntrega,
		TipoEntrega:      req.TipoEntrega,
		DireccionEntrega: req.DireccionEntrega,
		Tematica:         req.Tematica,
		Dedicatoria:      req.Dedicatoria,
		Notas:            req.Notas,
		DescuentoCOP:     req.DescuentoCOP,
		Items:            req.Items,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, ord)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) AddPayment(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req addPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta 'monto_cop'"})
		return
	}
	ord, err := h.service.AddPayment(c.Request.Context(), id, AddPaymentInput{
		MontoCOP:   req.MontoCOP,
		Metodo:     req.Metodo,
		Referencia: req.Referencia,
		Notas:      req.Notas,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, ord)
}

func (h *Handler) DeletePayment(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	payID, ok := parseID(c, "paymentId")
	if !ok {
		return
	}
	ord, err := h.service.DeletePayment(c.Request.Context(), id, payID)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, ord)
}

func (h *Handler) StartItemProduction(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		return
	}
	ord, err := h.service.StartItemProduction(c.Request.Context(), id, itemID)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, ord)
}

func (h *Handler) UploadImage(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	fileHeader, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "debes enviar un archivo en el campo 'image'"})
		return
	}
	if fileHeader.Size > maxImageBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "la imagen supera el máximo de 10 MB"})
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo abrir la imagen"})
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo leer la imagen"})
		return
	}
	ord, err := h.service.SaveImage(c.Request.Context(), id, data)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, ord)
}

func (h *Handler) DeleteImage(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	ord, err := h.service.DeleteImage(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, ord)
}

func parseID(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": param + " inválido"})
		return 0, false
	}
	return id, true
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrAlreadyInProduction):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		slog.Error("error interno en order handler", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
