package recipe

import (
	"context"
	"fmt"
	"math"
	"sort"

	"DolceDelizia.RecipeBook/internal/units"
)

type ScaleInput struct {
	TargetYield *float64
	Factor      *float64
}

type ScaledRecipe struct {
	RecetaID                 int64                    `json:"receta_id"`
	Nombre                   string                   `json:"nombre"`
	Factor                   float64                  `json:"factor"`
	RendimientoEsperado      float64                  `json:"rendimiento_esperado"`
	UnidadRendimiento        string                   `json:"unidad_rendimiento"`
	TiempoActivoTotalMin     float64                  `json:"tiempo_activo_total_min"`
	TiempoHornoTotalMin      float64                  `json:"tiempo_horno_total_min"`
	TiemposDesdeSubrecetas   bool                     `json:"tiempos_desde_subrecetas"`
	IngredientesConsolidados []ConsolidatedIngredient `json:"ingredientes_consolidados"`
	Desglose                 ScaledBreakdown          `json:"desglose"`
	Pasos                    []RecipeStep             `json:"pasos,omitempty"`
}

type ConsolidatedIngredient struct {
	IngredienteID int64   `json:"ingrediente_id"`
	CantidadTotal float64 `json:"cantidad_total"`
	Unidad        string  `json:"unidad"`
}

type ScaledBreakdown struct {
	Ingredientes []RecipeIngredient `json:"ingredientes,omitempty"`
	SubRecetas   []ScaledSubRecipe  `json:"sub_recetas,omitempty"`
}

type ScaledSubRecipe struct {
	SubRecetaID      int64              `json:"sub_receta_id"`
	Nombre           string             `json:"nombre"`
	CantidadObjetivo float64            `json:"cantidad_objetivo"`
	Factor           float64            `json:"factor"`
	Ingredientes     []RecipeIngredient `json:"ingredientes,omitempty"`
	SubRecetas       []ScaledSubRecipe  `json:"sub_recetas,omitempty"`
}

func (s *Service) Scale(ctx context.Context, id int64, input ScaleInput) (*ScaledRecipe, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if (input.TargetYield == nil && input.Factor == nil) || (input.TargetYield != nil && input.Factor != nil) {
		return nil, fmt.Errorf("%w: debes enviar 'target_yield' o 'factor' (solo uno)", ErrInvalidInput)
	}

	root, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var factor float64
	if input.Factor != nil {
		if *input.Factor <= 0 {
			return nil, fmt.Errorf("%w: factor debe ser mayor a 0", ErrInvalidInput)
		}
		factor = *input.Factor
	} else {
		if *input.TargetYield <= 0 {
			return nil, fmt.Errorf("%w: target_yield debe ser mayor a 0", ErrInvalidInput)
		}
		factor = *input.TargetYield / root.RendimientoBase
	}

	consolidated := make(map[int64]*ConsolidatedIngredient)
	visited := map[int64]bool{root.ID: true}

	breakdown, activeMin, ovenMin, fromSubs, err := s.scaleNode(ctx, root, factor, visited, consolidated)
	if err != nil {
		return nil, err
	}

	totals := make([]ConsolidatedIngredient, 0, len(consolidated))
	for _, item := range consolidated {
		item.CantidadTotal = round2(item.CantidadTotal)
		totals = append(totals, *item)
	}
	sort.Slice(totals, func(i, j int) bool {
		return totals[i].IngredienteID < totals[j].IngredienteID
	})

	return &ScaledRecipe{
		RecetaID:                 root.ID,
		Nombre:                   root.Nombre,
		Factor:                   round2(factor),
		RendimientoEsperado:      round2(root.RendimientoBase * factor),
		UnidadRendimiento:        root.UnidadRendimiento,
		TiempoActivoTotalMin:     round2(activeMin),
		TiempoHornoTotalMin:      round2(ovenMin),
		TiemposDesdeSubrecetas:   fromSubs,
		IngredientesConsolidados: totals,
		Desglose:                 breakdown,
		Pasos:                    root.Pasos,
	}, nil
}

func (s *Service) scaleNode(
	ctx context.Context,
	rec *Recipe,
	factor float64,
	visited map[int64]bool,
	consolidated map[int64]*ConsolidatedIngredient,
) (ScaledBreakdown, float64, float64, bool, error) {
	var out ScaledBreakdown

	for _, ing := range rec.Ingredientes {
		qty := round2(ing.Cantidad * factor)
		out.Ingredientes = append(out.Ingredientes, RecipeIngredient{
			IngredienteID: ing.IngredienteID,
			Cantidad:      qty,
			Unidad:        ing.Unidad,
			Notas:         ing.Notas,
		})

		if acc, exists := consolidated[ing.IngredienteID]; exists {
			if converted, ok := units.Convert(ing.Cantidad*factor, ing.Unidad, acc.Unidad); ok {
				acc.CantidadTotal += converted
			} else {
				acc.CantidadTotal += ing.Cantidad * factor
			}
		} else {
			consolidated[ing.IngredienteID] = &ConsolidatedIngredient{
				IngredienteID: ing.IngredienteID,
				CantidadTotal: ing.Cantidad * factor,
				Unidad:        ing.Unidad,
			}
		}
	}

	subActiveTotal := 0.0
	subOvenTotal := 0.0
	anyChildFromSubs := false

	for _, sub := range rec.SubRecetas {
		if visited[sub.SubRecetaID] {
			return ScaledBreakdown{}, 0, 0, false, fmt.Errorf("%w: receta %d -> sub-receta %d", ErrCycleDetected, rec.ID, sub.SubRecetaID)
		}

		subRec, err := s.repo.GetByID(ctx, sub.SubRecetaID)
		if err != nil {
			return ScaledBreakdown{}, 0, 0, false, err
		}

		targetQty := sub.Cantidad * factor
		subFactor := targetQty / subRec.RendimientoBase

		visited[subRec.ID] = true
		subBreakdown, childActive, childOven, childFromSubs, err := s.scaleNode(ctx, subRec, subFactor, visited, consolidated)
		delete(visited, subRec.ID)
		if err != nil {
			return ScaledBreakdown{}, 0, 0, false, err
		}

		subActiveTotal += childActive
		subOvenTotal += childOven
		if childActive > 0 || childOven > 0 || childFromSubs {
			anyChildFromSubs = true
		}

		out.SubRecetas = append(out.SubRecetas, ScaledSubRecipe{
			SubRecetaID:      subRec.ID,
			Nombre:           subRec.Nombre,
			CantidadObjetivo: round2(targetQty),
			Factor:           round2(subFactor),
			Ingredientes:     subBreakdown.Ingredientes,
			SubRecetas:       subBreakdown.SubRecetas,
		})
	}

	ownActive := rec.TiempoActivoMin * factor
	ownOven := rec.TiempoHornoMin * factor
	if rec.SobreescribirTiempoSubrecetas {
		return out, ownActive, ownOven, false, nil
	}

	return out, ownActive + subActiveTotal, ownOven + subOvenTotal, anyChildFromSubs, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
