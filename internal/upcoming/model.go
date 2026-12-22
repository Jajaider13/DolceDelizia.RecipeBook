package upcoming

import "time"

type Status string

const (
	StatusIdea        Status = "idea"
	StatusPlanificado Status = "planificado"
	StatusEnProceso   Status = "en_proceso"
	StatusCompletado  Status = "completado"
)

type Creation struct {
	ID            int64     `json:"id"`
	Titulo        string    `json:"titulo"`
	Descripcion   string    `json:"descripcion,omitempty"`
	FechaObjetivo string    `json:"fecha_objetivo,omitempty"`
	Estado        Status    `json:"estado"`
	RecetaID      *int64    `json:"receta_id,omitempty"`
	RecetaNombre  string    `json:"receta_nombre,omitempty"`
	Etiquetas     []string  `json:"etiquetas"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateInput struct {
	Titulo        string
	Descripcion   string
	FechaObjetivo string
	Estado        Status
	RecetaID      *int64
	Etiquetas     []string
}

type UpdateInput struct {
	Titulo        *string
	Descripcion   *string
	FechaObjetivo *string
	Estado        *Status
	RecetaID      *int64
	ClearRecetaID bool
	Etiquetas     *[]string
}

type ListParams struct {
	Estado string
	Query  string
	Limit  int
	Offset int
}
