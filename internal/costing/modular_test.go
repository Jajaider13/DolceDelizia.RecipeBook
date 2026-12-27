package costing_test

import (
	"context"
	"errors"
	"testing"

	"DolceDelizia.RecipeBook/internal/costing"
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/recipe"
)

func TestCalculateModularCombinesLayersConsolidatesIngredientsAndAppliesRealMargin(t *testing.T) {
	ingSvc, recSvc, costSvc := setupServices(t)
	ctx := context.Background()

	harina, _ := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre: "Harina", UnidadBase: "g", PrecioCompra: 10000, CantidadCompra: 1000, UnidadCompra: "g",
	})
	choco, _ := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre: "Chocolate", UnidadBase: "g", PrecioCompra: 40000, CantidadCompra: 1000, UnidadCompra: "g",
	})
	crema, _ := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre: "Crema", UnidadBase: "ml", PrecioCompra: 20000, CantidadCompra: 1000, UnidadCompra: "ml",
	})

	bizcocho, _ := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Bizcocho Vainilla",
		Clasificacion:     "masas",
		RendimientoBase:   10,
		UnidadRendimiento: "porciones",
		TiempoActivoMin:   30,
		TiempoHornoMin:    40,
		Ingredientes:      []recipe.RecipeIngredient{{IngredienteID: int64(harina.ID), Cantidad: 500, Unidad: "g"}},
	})
	relleno, _ := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Ganache Chocolate",
		Clasificacion:     "rellenos",
		RendimientoBase:   400,
		UnidadRendimiento: "g",
		TiempoActivoMin:   15,
		Ingredientes: []recipe.RecipeIngredient{
			{IngredienteID: int64(choco.ID), Cantidad: 200, Unidad: "g"},
			{IngredienteID: int64(crema.ID), Cantidad: 200, Unidad: "ml"},
		},
	})
	cobertura, _ := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Buttercream Choco",
		Clasificacion:     "coberturas",
		RendimientoBase:   300,
		UnidadRendimiento: "g",
		TiempoActivoMin:   20,
		Ingredientes:      []recipe.RecipeIngredient{{IngredienteID: int64(choco.ID), Cantidad: 100, Unidad: "g"}},
	})

	_, err := costSvc.SaveConfig(ctx, costing.Config{
		TarifaHoraTrabajo:     12000,
		ModoServicios:         costing.ModoServiciosPorcentaje,
		ServiciosPct:          10,
		CrecimientoPct:        10,
		MargenGananciaPct:     30,
		MargenMinimoAlertaPct: 20,
		RedondeoCOP:           500,
	})
	if err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	globalFactor := 1.5
	res, err := costSvc.CalculateModular(ctx, costing.ModularCalculateInput{
		Nombre:               "Torta Personalizada",
		RendimientoObjetivo:  15,
		UnidadRendimiento:    "porciones",
		FactorGlobal:         &globalFactor,
		TiempoArmadoExtraMin: 25,
		Componentes: []costing.ModularComponentInput{
			{Rol: "Bizcocho", RecetaID: bizcocho.ID},
			{Rol: "Relleno", RecetaID: relleno.ID},
			{Rol: "Cobertura", RecetaID: cobertura.ID},
		},
		ExtrasPuntuales: []costing.ExtraCostItem{
			{Nombre: "Topper", Categoria: "decoracion", Monto: 12000, EsEscalable: false, EsEstimado: true},
		},
	})
	if err != nil {
		t.Fatalf("CalculateModular: %v", err)
	}

	if len(res.Componentes) != 3 {
		t.Fatalf("expected 3 component summaries, got %d", len(res.Componentes))
	}

	// Chocolate debe consolidarse de relleno (200) + cobertura (100) * 1.5 = 450 g
	foundChoco := false
	for _, line := range res.Ingredientes {
		if line.IngredienteID == int64(choco.ID) {
			foundChoco = true
			if line.Cantidad != 450 {
				t.Fatalf("expected consolidated Chocolate 450 g, got %v", line.Cantidad)
			}
		}
	}
	if !foundChoco {
		t.Fatalf("expected Chocolate in consolidated ingredients")
	}

	// Tiempos: (30 + 15 + 20) * 1.5 + 25 = 122.5 min activos; 40 * 1.5 = 60 min horno
	if res.TiempoActivoMin != 122.5 || res.TiempoHornoMin != 60 {
		t.Fatalf("unexpected times: active=%v oven=%v", res.TiempoActivoMin, res.TiempoHornoMin)
	}

	// Suma del desglose debe cuadrar al peso exacto con PrecioSugerido
	sum := 0.0
	for _, b := range res.DesglosePrecioSugerido {
		sum += b.MontoCOP
	}
	if sum != res.PrecioSugerido {
		t.Fatalf("breakdown sum %.0f != PrecioSugerido %.0f", sum, res.PrecioSugerido)
	}
}

func TestCalculateModularRejectsEmptyComponentsAndInvalidMargins(t *testing.T) {
	_, recSvc, costSvc := setupServices(t)
	ctx := context.Background()

	if _, err := costSvc.CalculateModular(ctx, costing.ModularCalculateInput{}); !errors.Is(err, costing.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty components, got %v", err)
	}

	rec, _ := recSvc.Create(ctx, recipe.CreateInput{
		Nombre: "Base", Clasificacion: "masas", RendimientoBase: 10, UnidadRendimiento: "porciones",
	})
	badMargin := 96.0
	if _, err := costSvc.CalculateModular(ctx, costing.ModularCalculateInput{
		Componentes:       []costing.ModularComponentInput{{Rol: "Bizcocho", RecetaID: rec.ID}},
		MargenGananciaPct: &badMargin,
	}); !errors.Is(err, costing.ErrInvalidMargins) {
		t.Fatalf("expected ErrInvalidMargins, got %v", err)
	}
}
