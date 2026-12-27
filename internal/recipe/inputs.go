package recipe

import (
	"encoding/json"
	"strings"
)

// NullableFloat distingue entre un campo ausente en JSON (Set=false),
// un valor explícito null (Set=true, Value=nil) y un número (Set=true, Value=&v).
type NullableFloat struct {
	Set   bool
	Value *float64
}

func (n *NullableFloat) UnmarshalJSON(data []byte) error {
	n.Set = true
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" {
		n.Value = nil
		return nil
	}
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	n.Value = &v
	return nil
}

type CreateInput struct {
	Nombre                        string
	Descripcion                   string
	Clasificacion                 string
	RendimientoBase               float64
	UnidadRendimiento             string
	EsFavorita                    bool
	TiempoActivoMin               float64
	TiempoHornoMin                float64
	SobreescribirTiempoSubrecetas bool
	CostoEstimadoRapido           *float64
	PrecioVentaFijado             *float64
	MargenGananciaPct             *float64
	CrecimientoPct                *float64
	ComisionPct                   *float64
	MermaCocinaPct                *float64
	ServiciosPct                  *float64
	MoldeDiametroCm               *float64
	MoldeAltoCm                   *float64
	Ingredientes                  []RecipeIngredient
	SubRecetas                    []RecipeSubRecipe
	Pasos                         []RecipeStep
	CostosExtra                   []RecipeExtraCost
}

type UpdateInput struct {
	Nombre                        *string
	Descripcion                   *string
	Clasificacion                 *string
	RendimientoBase               *float64
	UnidadRendimiento             *string
	EsFavorita                    *bool
	TiempoActivoMin               *float64
	TiempoHornoMin                *float64
	SobreescribirTiempoSubrecetas *bool
	CostoEstimadoRapido           NullableFloat
	PrecioVentaFijado             NullableFloat
	MargenGananciaPct             NullableFloat
	CrecimientoPct                NullableFloat
	ComisionPct                   NullableFloat
	MermaCocinaPct                NullableFloat
	ServiciosPct                  NullableFloat
	MoldeDiametroCm               NullableFloat
	MoldeAltoCm                   NullableFloat
	Ingredientes                  *[]RecipeIngredient
	SubRecetas                    *[]RecipeSubRecipe
	Pasos                         *[]RecipeStep
	CostosExtra                   *[]RecipeExtraCost
}

type PaginateParams struct {
	Limit         int
	Offset        int
	Clasificacion string
	Favorita      *bool
}
