package photo

import "time"

type Photo struct {
	ID           int64     `json:"id"`
	Titulo       string    `json:"titulo,omitempty"`
	Descripcion  string    `json:"descripcion,omitempty"`
	RecetaID     *int64    `json:"receta_id,omitempty"`
	RecetaNombre string    `json:"receta_nombre,omitempty"`
	ImagenPath   string    `json:"-"`
	ImagenURL    string    `json:"imagen_url"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateInput struct {
	Titulo      string
	Descripcion string
	RecetaID    *int64
	ImagenPath  string
}

type UpdateInput struct {
	Titulo        *string
	Descripcion   *string
	RecetaID      *int64
	ClearRecetaID bool
}

type ListParams struct {
	RecetaID int64
	Limit    int
	Offset   int
}
