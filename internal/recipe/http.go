package recipe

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
	g := rg.Group("/recipes")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/scale", h.Scale)
	g.PATCH("/:id/favorite", h.SetFavorite)
	g.POST("/:id/image", h.UploadImage)
	g.DELETE("/:id/image", h.DeleteImage)

}

type createRequest struct {
	Nombre                        string             `json:"nombre" binding:"required"`
	Descripcion                   string             `json:"descripcion"`
	Clasificacion                 string             `json:"clasificacion"`
	RendimientoBase               float64            `json:"rendimiento_base" binding:"required"`
	UnidadRendimiento             string             `json:"unidad_rendimiento"`
	EsFavorita                    bool               `json:"es_favorita"`
	TiempoActivoMin               float64            `json:"tiempo_activo_min"`
	TiempoHornoMin                float64            `json:"tiempo_horno_min"`
	SobreescribirTiempoSubrecetas bool               `json:"sobreescribir_tiempo_subrecetas"`
	CostoEstimadoRapido           *float64           `json:"costo_estimado_rapido"`
	PrecioVentaFijado             *float64           `json:"precio_venta_fijado"`
	MargenGananciaPct             *float64           `json:"margen_ganancia_pct"`
	CrecimientoPct                *float64           `json:"crecimiento_pct"`
	ComisionPct                   *float64           `json:"comision_pct"`
	MermaCocinaPct                *float64           `json:"merma_cocina_pct"`
	ServiciosPct                  *float64           `json:"servicios_pct"`
	MoldeDiametroCm               *float64           `json:"molde_diametro_cm"`
	MoldeAltoCm                   *float64           `json:"molde_alto_cm"`
	Ingredientes                  []RecipeIngredient `json:"ingredientes"`
	SubRecetas                    []RecipeSubRecipe  `json:"sub_recetas"`
	Pasos                         []RecipeStep       `json:"pasos"`
	CostosExtra                   []RecipeExtraCost  `json:"costos_extra"`
}

func (r createRequest) toInput() CreateInput {
	return CreateInput{
		Nombre:                        r.Nombre,
		Descripcion:                   r.Descripcion,
		Clasificacion:                 r.Clasificacion,
		RendimientoBase:               r.RendimientoBase,
		UnidadRendimiento:             r.UnidadRendimiento,
		EsFavorita:                    r.EsFavorita,
		TiempoActivoMin:               r.TiempoActivoMin,
		TiempoHornoMin:                r.TiempoHornoMin,
		SobreescribirTiempoSubrecetas: r.SobreescribirTiempoSubrecetas,
		CostoEstimadoRapido:           r.CostoEstimadoRapido,
		PrecioVentaFijado:             r.PrecioVentaFijado,
		MargenGananciaPct:             r.MargenGananciaPct,
		CrecimientoPct:                r.CrecimientoPct,
		ComisionPct:                   r.ComisionPct,
		MermaCocinaPct:                r.MermaCocinaPct,
		ServiciosPct:                  r.ServiciosPct,
		MoldeDiametroCm:               r.MoldeDiametroCm,
		MoldeAltoCm:                   r.MoldeAltoCm,
		Ingredientes:                  r.Ingredientes,
		SubRecetas:                    r.SubRecetas,
		Pasos:                         r.Pasos,
		CostosExtra:                   r.CostosExtra,
	}
}

type updateRequest struct {
	Nombre                        *string             `json:"nombre"`
	Descripcion                   *string             `json:"descripcion"`
	Clasificacion                 *string             `json:"clasificacion"`
	RendimientoBase               *float64            `json:"rendimiento_base"`
	UnidadRendimiento             *string             `json:"unidad_rendimiento"`
	EsFavorita                    *bool               `json:"es_favorita"`
	TiempoActivoMin               *float64            `json:"tiempo_activo_min"`
	TiempoHornoMin                *float64            `json:"tiempo_horno_min"`
	SobreescribirTiempoSubrecetas *bool               `json:"sobreescribir_tiempo_subrecetas"`
	CostoEstimadoRapido           NullableFloat       `json:"costo_estimado_rapido"`
	PrecioVentaFijado             NullableFloat       `json:"precio_venta_fijado"`
	MargenGananciaPct             NullableFloat       `json:"margen_ganancia_pct"`
	CrecimientoPct                NullableFloat       `json:"crecimiento_pct"`
	ComisionPct                   NullableFloat       `json:"comision_pct"`
	MermaCocinaPct                NullableFloat       `json:"merma_cocina_pct"`
	ServiciosPct                  NullableFloat       `json:"servicios_pct"`
	MoldeDiametroCm               NullableFloat       `json:"molde_diametro_cm"`
	MoldeAltoCm                   NullableFloat       `json:"molde_alto_cm"`
	Ingredientes                  *[]RecipeIngredient `json:"ingredientes"`
	SubRecetas                    *[]RecipeSubRecipe  `json:"sub_recetas"`
	Pasos                         *[]RecipeStep       `json:"pasos"`
	CostosExtra                   *[]RecipeExtraCost  `json:"costos_extra"`
}

func (r updateRequest) toInput() UpdateInput {
	return UpdateInput{
		Nombre:                        r.Nombre,
		Descripcion:                   r.Descripcion,
		Clasificacion:                 r.Clasificacion,
		RendimientoBase:               r.RendimientoBase,
		UnidadRendimiento:             r.UnidadRendimiento,
		EsFavorita:                    r.EsFavorita,
		TiempoActivoMin:               r.TiempoActivoMin,
		TiempoHornoMin:                r.TiempoHornoMin,
		SobreescribirTiempoSubrecetas: r.SobreescribirTiempoSubrecetas,
		CostoEstimadoRapido:           r.CostoEstimadoRapido,
		PrecioVentaFijado:             r.PrecioVentaFijado,
		MargenGananciaPct:             r.MargenGananciaPct,
		CrecimientoPct:                r.CrecimientoPct,
		ComisionPct:                   r.ComisionPct,
		MermaCocinaPct:                r.MermaCocinaPct,
		ServiciosPct:                  r.ServiciosPct,
		MoldeDiametroCm:               r.MoldeDiametroCm,
		MoldeAltoCm:                   r.MoldeAltoCm,
		Ingredientes:                  r.Ingredientes,
		SubRecetas:                    r.SubRecetas,
		Pasos:                         r.Pasos,
		CostosExtra:                   r.CostosExtra,
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o faltan campos obligatorios ('nombre', 'rendimiento_base')"})
		return
	}

	rec, err := h.service.Create(c.Request.Context(), req.toInput())
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, rec)
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	clasificacion := c.Query("clasificacion")

	var favorita *bool
	switch c.Query("favorita") {
	case "true", "1":
		v := true
		favorita = &v
	case "false", "0":
		v := false
		favorita = &v
	}

	items, err := h.service.List(c.Request.Context(), PaginateParams{
		Limit:         limit,
		Offset:        offset,
		Clasificacion: clasificacion,
		Favorita:      favorita,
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

	rec, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, rec)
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

	rec, err := h.service.Update(c.Request.Context(), id, req.toInput())
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, rec)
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

// ----- SCALE ------

type scaleRequest struct {
	TargetYield *float64 `json:"target_yield"`
	Factor      *float64 `json:"factor"`
}

func (h *Handler) Scale(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req scaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}

	res, err := h.service.Scale(c.Request.Context(), id, ScaleInput{
		TargetYield: req.TargetYield,
		Factor:      req.Factor,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

type favoriteRequest struct {
	EsFavorita *bool `json:"es_favorita" binding:"required"`
}

func (h *Handler) SetFavorite(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req favoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "bind JSON fallido", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido o falta el campo 'es_favorita'"})
		return
	}

	rec, err := h.service.SetFavorite(c.Request.Context(), id, *req.EsFavorita)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, rec)
}

// ----- IMAGE ------

func (h *Handler) UploadImage(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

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
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "abriendo imagen subida", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo leer la imagen"})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "leyendo imagen subida", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo leer la imagen"})
		return
	}
	if int64(len(data)) > maxImageBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "la imagen supera el máximo de 10 MB"})
		return
	}

	rec, err := h.service.SaveImage(c.Request.Context(), id, data)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, rec)
}

func (h *Handler) DeleteImage(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	rec, err := h.service.DeleteImage(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, rec)
}

// ------ UTILS -------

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

	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrSelfReference), errors.Is(err, ErrDependency):
		logRequestError(c, slog.LevelWarn, http.StatusBadRequest, "validación fallida", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		logRequestError(c, slog.LevelWarn, http.StatusNotFound, "recurso no encontrado", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrAlreadyExists), errors.Is(err, ErrInUse), errors.Is(err, ErrCycleDetected):
		logRequestError(c, slog.LevelWarn, http.StatusConflict, "conflicto de dominio", err)
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})

	default:
		logRequestError(c, slog.LevelError, http.StatusInternalServerError, "error interno en recipe handler", err)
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
