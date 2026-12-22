package pantry

import "time"

type Item struct {
	ID                int64     `json:"id"`
	IngredienteID     *int64    `json:"ingrediente_id,omitempty"`
	IngredienteNombre string    `json:"ingrediente_nombre,omitempty"`
	Nombre            string    `json:"nombre"`
	Categoria         string    `json:"categoria"`
	Cantidad          float64   `json:"cantidad"`
	Unidad            string    `json:"unidad"`
	PuntoReorden      float64   `json:"punto_reorden"`
	EnStock           bool      `json:"en_stock"`
	StockBajo         bool      `json:"stock_bajo"`
	Notas             string    `json:"notas,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type CreateInput struct {
	IngredienteID *int64
	Nombre        string
	Categoria     string
	Cantidad      float64
	Unidad        string
	PuntoReorden  float64
	Notas         string
}

type UpdateInput struct {
	IngredienteID      *int64
	ClearIngredienteID bool
	Nombre             *string
	Categoria          *string
	Cantidad           *float64
	Unidad             *string
	PuntoReorden       *float64
	Notas              *string
}

type ListParams struct {
	Categoria string
	InStock   *bool
	LowStock  bool
	Query     string
	Limit     int
	Offset    int
}
