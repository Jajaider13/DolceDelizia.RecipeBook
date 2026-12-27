package recipe

import "time"

type Recipe struct {
	ID                           int64              `json:"id"`
	Nombre                       string             `json:"nombre"`
	Descripcion                  string             `json:"descripcion,omitempty"`
	Clasificacion                string             `json:"clasificacion"`
	RendimientoBase              float64            `json:"rendimiento_base"`
	UnidadRendimiento            string             `json:"unidad_rendimiento"`
	ImagenPath                   string             `json:"-"`
	ImagenURL                    string             `json:"imagen_url,omitempty"`
	EsFavorita                   bool               `json:"es_favorita"`
	TiempoActivoMin              float64            `json:"tiempo_activo_min"`
	TiempoHornoMin               float64            `json:"tiempo_horno_min"`
	SobreescribirTiempoSubrecetas bool              `json:"sobreescribir_tiempo_subrecetas"`
	CostoEstimadoRapido          *float64           `json:"costo_estimado_rapido,omitempty"`
	PrecioVentaFijado            *float64           `json:"precio_venta_fijado,omitempty"`
	MargenGananciaPct            *float64           `json:"margen_ganancia_pct,omitempty"`
	CrecimientoPct               *float64           `json:"crecimiento_pct,omitempty"`
	ComisionPct                  *float64           `json:"comision_pct,omitempty"`
	MermaCocinaPct               *float64           `json:"merma_cocina_pct,omitempty"`
	ServiciosPct                 *float64           `json:"servicios_pct,omitempty"`
	MoldeDiametroCm              *float64           `json:"molde_diametro_cm,omitempty"`
	MoldeAltoCm                  *float64           `json:"molde_alto_cm,omitempty"`
	Ingredientes                 []RecipeIngredient `json:"ingredientes,omitempty"`
	SubRecetas                   []RecipeSubRecipe  `json:"sub_recetas,omitempty"`
	Pasos                        []RecipeStep       `json:"pasos,omitempty"`
	CostosExtra                  []RecipeExtraCost  `json:"costos_extra,omitempty"`
	CreatedAt                    time.Time          `json:"created_at"`
	UpdatedAt                    time.Time          `json:"updated_at"`
}

type RecipeIngredient struct {
	IngredienteID int64   `json:"ingrediente_id"`
	Cantidad      float64 `json:"cantidad"`
	Unidad        string  `json:"unidad"`
	Notas         string  `json:"notas,omitempty"`
}

type RecipeSubRecipe struct {
	SubRecetaID int64   `json:"sub_receta_id"`
	Cantidad    float64 `json:"cantidad"`
	Notas       string  `json:"notas,omitempty"`
}

type RecipeStep struct {
	Orden       int    `json:"orden"`
	Instruccion string `json:"instruccion"`
}

type RecipeExtraCost struct {
	ID          int64   `json:"id,omitempty"`
	Nombre      string  `json:"nombre"`
	Categoria   string  `json:"categoria"`
	Monto       float64 `json:"monto"`
	EsEscalable bool    `json:"es_escalable"`
	EsEstimado  bool    `json:"es_estimado"`
	Notas       string  `json:"notas,omitempty"`
}
