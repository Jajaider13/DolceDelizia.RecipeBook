package finance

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
	g := rg.Group("/finance")
	g.GET("/summary", h.Summary)
	g.GET("/expenses", h.ListExpenses)
	g.POST("/expenses", h.CreateExpense)
	g.DELETE("/expenses/:id", h.DeleteExpense)
}

type createExpenseRequest struct {
	Fecha     string          `json:"fecha" binding:"required"`
	Concepto  string          `json:"concepto" binding:"required"`
	Categoria ExpenseCategory `json:"categoria"`
	MontoCOP  float64         `json:"monto_cop" binding:"required"`
	EsFijo    bool            `json:"es_fijo"`
	Notas     string          `json:"notas"`
}

func (h *Handler) Summary(c *gin.Context) {
	sum, err := h.service.MonthlySummary(c.Request.Context(), c.Query("month"))
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, sum)
}

func (h *Handler) ListExpenses(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	items, err := h.service.ListExpenses(c.Request.Context(), ListExpensesParams{
		Month:     c.Query("month"),
		Categoria: c.Query("categoria"),
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) CreateExpense(c *gin.Context) {
	var req createExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o faltan 'fecha', 'concepto', 'monto_cop'"})
		return
	}
	exp, err := h.service.CreateExpense(c.Request.Context(), CreateExpenseInput{
		Fecha:     req.Fecha,
		Concepto:  req.Concepto,
		Categoria: req.Categoria,
		MontoCOP:  req.MontoCOP,
		EsFijo:    req.EsFijo,
		Notas:     req.Notas,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, exp)
}

func (h *Handler) DeleteExpense(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	if err := h.service.DeleteExpense(c.Request.Context(), id); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		slog.Error("error interno en finance handler", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
