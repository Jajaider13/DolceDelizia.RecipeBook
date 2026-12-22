package ingredient

import "time"

type Ingredient struct {
	ID         uint      `json:"id"`
	Nombre     string    `json:"nombre"`
	UnidadBase string    `json:"unidad_base"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateInput struct {
	Nombre     string
	UnidadBase string
}

type UpdateInput struct {
	Nombre     *string
	UnidadBase *string
}	
