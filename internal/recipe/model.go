package recipe

import "time"

type Recipe struct {
	ID                int64              `json:"id"`
	Nombre            string             `json:"nombre"`
	Descripcion       string             `json:"descripcion,omitempty"`
	Clasificacion     string             `json:"clasificacion"`
	RendimientoBase   float64            `json:"rendimiento_base"`
	UnidadRendimiento string             `json:"unidad_rendimiento"`
	ImagenPath        string             `json:"-"`
	ImagenURL         string             `json:"imagen_url,omitempty"`
	EsFavorita        bool               `json:"es_favorita"`
	Ingredientes      []RecipeIngredient `json:"ingredientes,omitempty"`
	SubRecetas        []RecipeSubRecipe  `json:"sub_recetas,omitempty"`
	Pasos             []RecipeStep       `json:"pasos,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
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
