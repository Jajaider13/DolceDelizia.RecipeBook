package photo

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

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
	g := rg.Group("/photos")
	g.GET("", h.List)
	g.POST("", h.Upload)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

type updateRequest struct {
	Titulo        *string `json:"titulo"`
	Descripcion   *string `json:"descripcion"`
	RecetaID      *int64  `json:"receta_id"`
	ClearRecetaID bool    `json:"clear_receta_id"`
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	recetaID, _ := strconv.ParseInt(c.DefaultQuery("receta_id", "0"), 10, 64)

	items, err := h.service.List(c.Request.Context(), ListParams{
		RecetaID: recetaID,
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("image")
	if err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "archivo 'image' faltante", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "debes enviar un archivo en el campo 'image'"})
		return
	}
	if fileHeader.Size > maxImageBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "la imagen supera el máximo de 10 MB"})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "abriendo foto subida", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo leer la imagen"})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "leyendo foto subida", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo leer la imagen"})
		return
	}
	if int64(len(data)) > maxImageBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "la imagen supera el máximo de 10 MB"})
		return
	}

	titulo := c.PostForm("titulo")
	descripcion := c.PostForm("descripcion")

	var recetaID *int64
	if raw := strings.TrimSpace(c.PostForm("receta_id")); raw != "" {
		parsed, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "receta_id inválido"})
			return
		}
		recetaID = &parsed
	}

	p, err := h.service.Upload(c.Request.Context(), titulo, descripcion, recetaID, data)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, p)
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

	p, err := h.service.Update(c.Request.Context(), id, UpdateInput{
		Titulo:        req.Titulo,
		Descripcion:   req.Descripcion,
		RecetaID:      req.RecetaID,
		ClearRecetaID: req.ClearRecetaID,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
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
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "error interno en photo handler", err)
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
