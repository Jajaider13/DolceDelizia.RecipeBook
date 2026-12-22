package note

import "time"

type Note struct {
	ID           int64     `json:"id"`
	Titulo       string    `json:"titulo"`
	Contenido    string    `json:"contenido"`
	Etiqueta     string    `json:"etiqueta,omitempty"`
	RecetaID     *int64    `json:"receta_id,omitempty"`
	RecetaNombre string    `json:"receta_nombre,omitempty"`
	Fijada       bool      `json:"fijada"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateInput struct {
	Titulo    string
	Contenido string
	Etiqueta  string
	RecetaID  *int64
	Fijada    bool
}

type UpdateInput struct {
	Titulo        *string
	Contenido     *string
	Etiqueta      *string
	RecetaID      *int64
	ClearRecetaID bool
	Fijada        *bool
}

type ListParams struct {
	Etiqueta string
	Fijada   *bool
	RecetaID int64
	Query    string
	Limit    int
	Offset   int
}
