package http

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"DolceDelizia.RecipeBook/internal/execution"
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/note"
	"DolceDelizia.RecipeBook/internal/pantry"
	"DolceDelizia.RecipeBook/internal/photo"
	"DolceDelizia.RecipeBook/internal/recipe"
	"DolceDelizia.RecipeBook/internal/trends"
	"DolceDelizia.RecipeBook/internal/upcoming"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Ingredient *ingredient.Handler
	Recipe     *recipe.Handler
	Execution  *execution.Handler
	Pantry     *pantry.Handler
	Note       *note.Handler
	Upcoming   *upcoming.Handler
	Photo      *photo.Handler
	Trends     *trends.Handler
}

func NewRouter(db *sql.DB, mediaDir string, h Handlers) *gin.Engine {
	r := gin.New()

	// Middlewares explícitos: Recovery evita que un panic tumbe todo el servidor
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "degraded",
				"db":     "down",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"db":     "up",
		})
	})

	r.GET("/media/:filename", func(c *gin.Context) {
		name := c.Param("filename")
		if name == "" || filepath.Base(name) != name || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		fullPath := filepath.Join(mediaDir, name)
		info, err := os.Stat(fullPath)
		if err != nil || info.IsDir() {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.File(fullPath)
	})

	v1 := r.Group("/api/v1")
	h.Ingredient.RegisterRoutes(v1)
	h.Recipe.RegisterRoutes(v1)
	h.Execution.RegisterRoutes(v1)
	h.Pantry.RegisterRoutes(v1)
	h.Note.RegisterRoutes(v1)
	h.Upcoming.RegisterRoutes(v1)
	h.Photo.RegisterRoutes(v1)
	if h.Trends != nil {
		h.Trends.RegisterRoutes(v1)
	}

	return r
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
