package updater

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	onQuit  func()
}

func NewHandler(service *Service, onQuit func()) *Handler {
	return &Handler{
		service: service,
		onQuit:  onQuit,
	}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/system/update")
	g.GET("/check", h.Check)
	g.POST("/apply", h.Apply)
}

func (h *Handler) Check(c *gin.Context) {
	status := h.service.Check(c.Request.Context())
	c.JSON(http.StatusOK, status)
}

func (h *Handler) Apply(c *gin.Context) {
	res, err := h.service.Apply(c.Request.Context())
	if err != nil {
		switch {
		case errors.Is(err, ErrNoUpdateAvailable):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, ErrUnsupportedAsset):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.Is(err, ErrChecksumMismatch):
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		case errors.Is(err, ErrDownloadFailed):
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		default:
			slog.Error("error aplicando actualización", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno aplicando actualización"})
		}
		return
	}

	if res.ShouldQuit && h.onQuit != nil {
		time.AfterFunc(1200*time.Millisecond, h.onQuit)
	}
	c.JSON(http.StatusOK, res)
}
