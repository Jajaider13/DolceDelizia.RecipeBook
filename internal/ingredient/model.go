package ingredient

import (
	"strings"
	"time"

	"DolceDelizia.RecipeBook/internal/units"
)

const (
	TipoMateriaPrima = "materia_prima"
	TipoEmpaque      = "empaque"
)

type Ingredient struct {
	ID                    uint       `json:"id"`
	Nombre                string     `json:"nombre"`
	UnidadBase            string     `json:"unidad_base"`
	Tipo                  string     `json:"tipo"`
	PrecioCompra          float64    `json:"precio_compra"`
	CantidadCompra        float64    `json:"cantidad_compra"`
	UnidadCompra          string     `json:"unidad_compra"`
	MermaPct              float64    `json:"merma_pct"`
	CostoUnitarioEstimado float64    `json:"costo_unitario_estimado"`
	CostoPorUnidadBase    float64    `json:"costo_por_unidad_base"`
	TienePrecio           bool       `json:"tiene_precio"`
	PrecioEsEstimado      bool       `json:"precio_es_estimado"`
	Proveedor             string     `json:"proveedor,omitempty"`
	PrecioUpdatedAt       *time.Time `json:"precio_updated_at,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
}

type PriceHistoryEntry struct {
	ID                 int64     `json:"id"`
	IngredienteID      int64     `json:"ingrediente_id"`
	PrecioCompra       float64   `json:"precio_compra"`
	CantidadCompra     float64   `json:"cantidad_compra"`
	UnidadCompra       string    `json:"unidad_compra"`
	MermaPct           float64   `json:"merma_pct"`
	CostoPorUnidadBase float64   `json:"costo_por_unidad_base"`
	EsEstimado         bool      `json:"es_estimado"`
	Proveedor          string    `json:"proveedor,omitempty"`
	Notas              string    `json:"notas,omitempty"`
	VariacionPct       *float64  `json:"variacion_pct,omitempty"`
	RegistradoAt       time.Time `json:"registrado_at"`
}

type CreateInput struct {
	Nombre                string
	UnidadBase            string
	Tipo                  string
	PrecioCompra          float64
	CantidadCompra        float64
	UnidadCompra          string
	MermaPct              float64
	CostoUnitarioEstimado float64
	Proveedor             string
	PrecioNotas           string
}

type UpdateInput struct {
	Nombre                *string
	UnidadBase            *string
	Tipo                  *string
	PrecioCompra          *float64
	CantidadCompra        *float64
	UnidadCompra          *string
	MermaPct              *float64
	CostoUnitarioEstimado *float64
	Proveedor             *string
	PrecioNotas           *string
}

// ComputeUnitBaseCost calcula el costo por unidad base del ingrediente en COP.
// Si tiene precio y cantidad de compra válidos, usa esa presentación descontando la merma.
// De lo contrario, si tiene costo_unitario_estimado > 0, usa ese valor y marca isEstimated = true.
func ComputeUnitBaseCost(
	unidadBase string,
	precioCompra, cantidadCompra float64,
	unidadCompra string,
	mermaPct, costoEstimado float64,
) (cost float64, isEstimated bool, ok bool) {
	if precioCompra > 0 && cantidadCompra > 0 {
		uCompra := strings.TrimSpace(unidadCompra)
		if uCompra == "" {
			uCompra = unidadBase
		}
		qtyInBase, convOK := units.Convert(cantidadCompra, uCompra, unidadBase)
		if !convOK || qtyInBase <= 0 || mermaPct < 0 || mermaPct >= 100 {
			return 0, false, false
		}
		usable := qtyInBase * (1 - mermaPct/100)
		if usable <= 0 {
			return 0, false, false
		}
		return precioCompra / usable, false, true
	}

	if costoEstimado > 0 {
		return costoEstimado, true, true
	}

	return 0, false, false
}

func (i *Ingredient) hydrateCost() {
	cost, isEst, ok := ComputeUnitBaseCost(
		i.UnidadBase,
		i.PrecioCompra,
		i.CantidadCompra,
		i.UnidadCompra,
		i.MermaPct,
		i.CostoUnitarioEstimado,
	)
	i.CostoPorUnidadBase = cost
	i.TienePrecio = ok && cost > 0
	i.PrecioEsEstimado = ok && isEst
}
