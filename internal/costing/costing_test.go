package costing_test

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"testing"

	"DolceDelizia.RecipeBook/internal/costing"
	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/recipe"
)

func setupServices(t *testing.T) (*ingredient.Service, *recipe.Service, *costing.Service) {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ingSvc := ingredient.NewService(ingredient.NewRepository(db))
	recSvc := recipe.NewService(recipe.NewRepository(db), t.TempDir())
	costSvc := costing.NewService(costing.NewRepository(db), recSvc, ingSvc)
	return ingSvc, recSvc, costSvc
}

func TestConfigStartsAtZeroAndValidatesMargins(t *testing.T) {
	_, _, costSvc := setupServices(t)
	ctx := context.Background()

	cfg, err := costSvc.GetConfig(ctx)
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if cfg.Configurado {
		t.Fatalf("expected Configurado=false initially")
	}
	if cfg.Moneda != "COP" || cfg.TarifaHoraTrabajo != 0 || cfg.MargenGananciaPct != 0 || cfg.RedondeoCOP != 0 {
		t.Fatalf("expected zero COP config, got %+v", cfg)
	}

	// Suma de porcentajes >= 95 debe fallar
	_, err = costSvc.SaveConfig(ctx, costing.Config{
		ModoServicios:     costing.ModoServiciosPorcentaje,
		CrecimientoPct:    35,
		MargenGananciaPct: 60,
	})
	if !errors.Is(err, costing.ErrInvalidMargins) {
		t.Fatalf("expected ErrInvalidMargins, got %v", err)
	}

	// Guardar configuración válida
	saved, err := costSvc.SaveConfig(ctx, costing.Config{
		TarifaHoraTrabajo:     15000,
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
	if !saved.Configurado {
		t.Fatalf("expected Configurado=true after save")
	}
}

func TestIngredientPricingMermaEstimatedAndHistory(t *testing.T) {
	ingSvc, _, _ := setupServices(t)
	ctx := context.Background()

	// 1 kg a $20.000 con 20% merma => 800 g útiles => $25/g
	fresa, err := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre:         "Fresa",
		UnidadBase:     "g",
		PrecioCompra:   20000,
		CantidadCompra: 1,
		UnidadCompra:   "kg",
		MermaPct:       20,
		Proveedor:      "Plaza",
	})
	if err != nil {
		t.Fatalf("Create fresa: %v", err)
	}
	if !fresa.TienePrecio || fresa.PrecioEsEstimado {
		t.Fatalf("expected exact price, got tiene=%v est=%v", fresa.TienePrecio, fresa.PrecioEsEstimado)
	}
	if math.Abs(fresa.CostoPorUnidadBase-25.0) > 1e-6 {
		t.Fatalf("expected 25 COP/g, got %v", fresa.CostoPorUnidadBase)
	}

	// Actualizar precio a $24.000 => $30/g (+20%)
	newPrice := 24000.0
	nota := "Subió en temporada"
	updated, err := ingSvc.Update(ctx, int64(fresa.ID), ingredient.UpdateInput{
		PrecioCompra: &newPrice,
		PrecioNotas:  &nota,
	})
	if err != nil {
		t.Fatalf("Update fresa: %v", err)
	}
	if math.Abs(updated.CostoPorUnidadBase-30.0) > 1e-6 {
		t.Fatalf("expected 30 COP/g, got %v", updated.CostoPorUnidadBase)
	}

	hist, err := ingSvc.ListPriceHistory(ctx, int64(fresa.ID), 10)
	if err != nil {
		t.Fatalf("ListPriceHistory: %v", err)
	}
	if len(hist) != 2 {
		t.Fatalf("expected 2 price history entries, got %d", len(hist))
	}
	if hist[0].VariacionPct == nil || math.Abs(*hist[0].VariacionPct-20.0) > 0.01 {
		t.Fatalf("expected +20%% variation on latest entry, got %v", hist[0].VariacionPct)
	}

	// Costo estimado directo
	esencia, err := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre:                "Esencia vainilla",
		UnidadBase:            "ml",
		CostoUnitarioEstimado: 80,
	})
	if err != nil {
		t.Fatalf("Create esencia: %v", err)
	}
	if !esencia.TienePrecio || !esencia.PrecioEsEstimado || esencia.CostoPorUnidadBase != 80 {
		t.Fatalf("expected estimated cost 80, got %+v", esencia)
	}
}

func TestRealMarginFormulaRoundingAndBreakdownSum(t *testing.T) {
	ingSvc, recSvc, costSvc := setupServices(t)
	ctx := context.Background()

	// Ingrediente exacto: 1000 g a $50.000 => $50/g
	choco, err := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre:         "Chocolate",
		UnidadBase:     "g",
		PrecioCompra:   50000,
		CantidadCompra: 1000,
		UnidadCompra:   "g",
	})
	if err != nil {
		t.Fatalf("Create choco: %v", err)
	}

	// Receta que usa 1000 g => COT = 50.000 (tarifa hora 0, servicios 0)
	rec, err := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Torta Base",
		Clasificacion:     "pasteleria",
		RendimientoBase:   10,
		UnidadRendimiento: "porciones",
		Ingredientes: []recipe.RecipeIngredient{
			{IngredienteID: int64(choco.ID), Cantidad: 1000, Unidad: "g"},
		},
	})
	if err != nil {
		t.Fatalf("Create recipe: %v", err)
	}

	// Config: 10% crecimiento, 30% ganancia, redondeo $500 COP
	// Precio base = 50000 / (1 - 0.40) = 83333.33 -> redondeado arriba $500 = 83500
	_, err = costSvc.SaveConfig(ctx, costing.Config{
		ModoServicios:         costing.ModoServiciosPorcentaje,
		CrecimientoPct:        10,
		MargenGananciaPct:     30,
		MargenMinimoAlertaPct: 20,
		RedondeoCOP:           500,
	})
	if err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	res, err := costSvc.CalculateRecipe(ctx, rec.ID, costing.CalculateInput{})
	if err != nil {
		t.Fatalf("CalculateRecipe: %v", err)
	}
	if res.CostoOperativoTotal != 50000 {
		t.Fatalf("expected COT=50000, got %v", res.CostoOperativoTotal)
	}
	if res.PrecioSugerido != 83500 {
		t.Fatalf("expected PrecioSugerido=83500, got %v", res.PrecioSugerido)
	}

	// La suma exacta de todas las partidas del desglose debe cuadrar al peso con PrecioSugerido
	sum := 0.0
	for _, b := range res.DesglosePrecioSugerido {
		sum += b.MontoCOP
	}
	if sum != res.PrecioSugerido {
		t.Fatalf("breakdown sum %.0f != PrecioSugerido %.0f", sum, res.PrecioSugerido)
	}
}

func TestSubRecipeTimesServicesDetailedExtrasAndFixedPriceAlert(t *testing.T) {
	ingSvc, recSvc, costSvc := setupServices(t)
	ctx := context.Background()

	harina, _ := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre: "Harina", UnidadBase: "g", PrecioCompra: 10000, CantidadCompra: 1000, UnidadCompra: "g",
	})
	crema, _ := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre: "Crema", UnidadBase: "ml", PrecioCompra: 20000, CantidadCompra: 1, UnidadCompra: "l",
	})

	// Sub-receta: Relleno (base 500 g, 30 min activos, 0 horno, usa 500 ml crema = $10.000)
	relleno, err := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Relleno",
		Clasificacion:     "rellenos",
		RendimientoBase:   500,
		UnidadRendimiento: "g",
		TiempoActivoMin:   30,
		Ingredientes: []recipe.RecipeIngredient{
			{IngredienteID: int64(crema.ID), Cantidad: 500, Unidad: "ml"},
		},
	})
	if err != nil {
		t.Fatalf("Create relleno: %v", err)
	}

	// Receta principal: Torta (base 10 porciones, 60 min activos + 60 min horno, usa 1000 g harina ($10.000) + 500 g relleno ($10.000))
	// Extra fijo: Caja $5.000; Extra escalable: Topper $2.000
	precioFijado := 40000.0
	torta, err := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Torta Rellena",
		Clasificacion:     "pasteleria",
		RendimientoBase:   10,
		UnidadRendimiento: "porciones",
		TiempoActivoMin:   60,
		TiempoHornoMin:    60,
		PrecioVentaFijado: &precioFijado,
		Ingredientes: []recipe.RecipeIngredient{
			{IngredienteID: int64(harina.ID), Cantidad: 1000, Unidad: "g"},
		},
		SubRecetas: []recipe.RecipeSubRecipe{
			{SubRecetaID: relleno.ID, Cantidad: 500},
		},
		CostosExtra: []recipe.RecipeExtraCost{
			{Nombre: "Caja", Categoria: "empaque", Monto: 5000, EsEscalable: false},
			{Nombre: "Topper", Categoria: "decoracion", Monto: 2000, EsEscalable: true, EsEstimado: true},
		},
	})
	if err != nil {
		t.Fatalf("Create torta: %v", err)
	}

	// Modo servicios detallado: $2.000/h horno, gastos fijos $100.000 / 100h = $1.000/h activa, tarifa trabajo $10.000/h
	_, err = costSvc.SaveConfig(ctx, costing.Config{
		TarifaHoraTrabajo:     10000,
		ModoServicios:         costing.ModoServiciosDetallado,
		CostoHoraHorno:        2000,
		GastosFijosMensuales:  100000,
		HorasProductivasMes:   100,
		CrecimientoPct:        10,
		MargenGananciaPct:     30,
		MargenMinimoAlertaPct: 20,
		RedondeoCOP:           1000,
	})
	if err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	// Factor 1:
	// Materia prima = 10.000 + 10.000 = 20.000
	// Extras = 5.000 + 2.000 = 7.000 (+ puntual 3.000 => 10.000)
	// Tiempo activo = 60 + 30 = 90 min (1.5h) => mano obra = 15.000
	// Servicios = (1h horno * 2000) + (1.5h activa * 1000) = 3500
	// COT = 20000 + 10000 + 15000 + 3500 = 48500
	// Precio fijado = 40.000 < COT => pérdida!
	res, err := costSvc.CalculateRecipe(ctx, torta.ID, costing.CalculateInput{
		ExtrasPuntuales: []costing.ExtraCostItem{
			{Nombre: "Flores", Categoria: "decoracion", Monto: 3000, EsEstimado: true},
		},
	})
	if err != nil {
		t.Fatalf("CalculateRecipe: %v", err)
	}
	if res.TiempoActivoMin != 90 || !res.TiempoIncluyeSubrecetas {
		t.Fatalf("expected 90 active min including sub-recipe, got %v (fromSubs=%v)", res.TiempoActivoMin, res.TiempoIncluyeSubrecetas)
	}
	if res.CostoMateriaPrima != 20000 || res.CostoExtras != 10000 || res.CostoManoObra != 15000 || res.CostoServicios != 3500 {
		t.Fatalf("unexpected costs: mp=%v ex=%v mo=%v srv=%v", res.CostoMateriaPrima, res.CostoExtras, res.CostoManoObra, res.CostoServicios)
	}
	if res.PrecioFijadoEval == nil || res.PrecioFijadoEval.EstadoMargen != costing.EstadoPerdida {
		t.Fatalf("expected perdida status for fixed price below COT, got %+v", res.PrecioFijadoEval)
	}

	// Probar sobreescribir_tiempo_subrecetas = true
	override := true
	_, err = recSvc.Update(ctx, torta.ID, recipe.UpdateInput{SobreescribirTiempoSubrecetas: &override})
	if err != nil {
		t.Fatalf("Update override time: %v", err)
	}
	res2, err := costSvc.CalculateRecipe(ctx, torta.ID, costing.CalculateInput{})
	if err != nil {
		t.Fatalf("CalculateRecipe after override: %v", err)
	}
	if res2.TiempoActivoMin != 60 || res2.TiempoIncluyeSubrecetas {
		t.Fatalf("expected 60 active min without sub-recipes, got %v (fromSubs=%v)", res2.TiempoActivoMin, res2.TiempoIncluyeSubrecetas)
	}

	// Verificar overview detecta la alerta
	ov, err := costSvc.Overview(ctx)
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if ov.Resumen.RecetasEnAlerta < 1 {
		t.Fatalf("expected at least 1 recipe in alert, got %+v", ov.Resumen)
	}
}
