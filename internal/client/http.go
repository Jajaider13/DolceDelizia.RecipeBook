package client

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/clients")
	g.GET("/reminders", h.UpcomingReminders)
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:id", h.GetByID)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

type createRequest struct {
	Nombre           string        `json:"nombre" binding:"required"`
	Telefono         string        `json:"telefono"`
	Instagram        string        `json:"instagram"`
	Direccion        string        `json:"direccion"`
	Alergias         string        `json:"alergias"`
	Gustos           string        `json:"gustos"`
	Notas            string        `json:"notas"`
	FechasEspeciales []SpecialDate `json:"fechas_especiales"`
}

type updateRequest struct {
	Nombre           *string        `json:"nombre"`
	Telefono         *string        `json:"telefono"`
	Instagram        *string        `json:"instagram"`
	Direccion        *string        `json:"direccion"`
	Alergias         *string        `json:"alergias"`
	Gustos           *string        `json:"gustos"`
	Notas            *string        `json:"notas"`
	FechasEspeciales *[]SpecialDate `json:"fechas_especiales"`
}

func (h *Handler) List(c *gin.Context) {
	onlyAllergies := c.Query("only_allergies") == "true" || c.Query("only_allergies") == "1"
	items, err := h.service.List(c.Request.Context(), ListParams{
		Query:             c.Query("q"),
		OnlyWithAllergies: onlyAllergies,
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta 'nombre'"})
		return
	}
	created, err := h.service.Create(c.Request.Context(), CreateInput{
		Nombre:           req.Nombre,
		Telefono:         req.Telefono,
		Instagram:        req.Instagram,
		Direccion:        req.Direccion,
		Alergias:         req.Alergias,
		Gustos:           req.Gustos,
		Notas:            req.Notas,
		FechasEspeciales: req.FechasEspeciales,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	detail, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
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
	updated, err := h.service.Update(c.Request.Context(), id, UpdateInput{
		Nombre:           req.Nombre,
		Telefono:         req.Telefono,
		Instagram:        req.Instagram,
		Direccion:        req.Direccion,
		Alergias:         req.Alergias,
		Gustos:           req.Gustos,
		Notas:            req.Notas,
		FechasEspeciales: req.FechasEspeciales,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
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

func (h *Handler) UpcomingReminders(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	reminders, err := h.service.UpcomingReminders(c.Request.Context(), days, time.Now())
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": reminders})
}

func parseID(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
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
	default:
		slog.Error("error interno en clientes", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno procesando cliente"})
	}
}
