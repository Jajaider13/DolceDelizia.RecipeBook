package execution

import (
	"time"

	"DolceDelizia.RecipeBook/internal/recipe"
)

type Status string

const (
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusCancelled  Status = "cancelled"
)

type StockDeduction struct {
	IngredienteID int64   `json:"ingrediente_id"`
	Nombre        string  `json:"nombre"`
	Requerido     float64 `json:"requerido"`
	Descontado    float64 `json:"descontado"`
	Faltante      float64 `json:"faltante,omitempty"`
	Unidad        string  `json:"unidad"`
	Estado        string  `json:"estado"`
	Detalle       string  `json:"detalle,omitempty"`
}

type CostSnapshot struct {
	Moneda                 string   `json:"moneda"`
	CostoBruto             float64  `json:"costo_bruto"`
	CostoOperativoTotal    float64  `json:"costo_operativo_total"`
	CostoEsperadoPorUnidad float64  `json:"costo_esperado_por_unidad"`
	CostoRealPorUnidad     *float64 `json:"costo_real_por_unidad,omitempty"`
	PrecioSugerido         float64  `json:"precio_sugerido"`
	PrecioFijado           *float64 `json:"precio_fijado,omitempty"`
	GananciaEsperadaCOP    float64  `json:"ganancia_esperada_cop"`
	CostoIncompleto        bool     `json:"costo_incompleto"`
	UsaEstimados           bool     `json:"usa_estimados"`
}

type Execution struct {
	ID                  int64               `json:"id"`
	RecetaID            int64               `json:"receta_id"`
	Estado              Status              `json:"estado"`
	Factor              float64             `json:"factor"`
	RendimientoEsperado float64             `json:"rendimiento_esperado"`
	UnidadRendimiento   string              `json:"unidad_rendimiento"`
	RendimientoReal     *float64            `json:"rendimiento_real,omitempty"`
	VarianzaPct         *float64            `json:"varianza_pct,omitempty"`
	Notas               string              `json:"notas,omitempty"`
	Snapshot            recipe.ScaledRecipe `json:"snapshot"`
	CostoSnapshot       *CostSnapshot       `json:"costo_snapshot,omitempty"`
	StockDeductions     []StockDeduction    `json:"stock_deductions,omitempty"`
	StartedAt           time.Time           `json:"started_at"`
	CompletedAt         *time.Time          `json:"completed_at,omitempty"`
}

type StartInput struct {
	RecetaID    int64
	TargetYield *float64
	Factor      *float64
	Notas       string
}

type FinishInput struct {
	Estado          Status
	RendimientoReal *float64
	Notas           *string
}

type ListParams struct {
	RecetaID int64
	Estado   string
	Limit    int
	Offset   int
}
