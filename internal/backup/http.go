package backup

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/system")
	g.GET("/backup", h.Export)
	g.POST("/restore", h.Restore)
}

func (h *Handler) Export(c *gin.Context) {
	data, filename, err := h.service.ExportZip(c.Request.Context())
	if err != nil {
		slog.Error("error generando respaldo zip", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo generar el respaldo"})
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/zip", data)
}

func (h *Handler) Restore(c *gin.Context) {
	fileHeader, err := c.FormFile("backup")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "debes enviar un archivo .zip en el campo 'backup'"})
		return
	}
	if fileHeader.Size > maxBackupBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el archivo de respaldo supera el máximo de 200 MB"})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo abrir el archivo de respaldo"})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxBackupBytes+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo leer el archivo de respaldo"})
		return
	}

	summary, err := h.service.RestoreZip(c.Request.Context(), data)
	if err != nil {
		if errors.Is(err, ErrInvalidBackup) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		slog.Error("error restaurando respaldo zip", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo restaurar el respaldo"})
		return
	}

	c.JSON(http.StatusOK, summary)
}
