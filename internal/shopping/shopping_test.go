package shopping_test

import (
	"context"
	"path/filepath"
	"testing"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/execution"
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/order"
	"DolceDelizia.RecipeBook/internal/pantry"
	"DolceDelizia.RecipeBook/internal/recipe"
	"DolceDelizia.RecipeBook/internal/shopping"
)

func setupShoppingEnv(t *testing.T) (*shopping.Service, *order.Service, *recipe.Service, *ingredient.Service, *pantry.Service) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := database.OpenSQLite(ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ingSvc := ingredient.NewService(ingredient.NewRepository(db))
	recSvc := recipe.NewService(recipe.NewRepository(db), dir)
	pantrySvc := pantry.NewService(pantry.NewRepository(db))
	execSvc := execution.NewService(execution.NewRepository(db), recSvc)
	ordSvc := order.NewService(order.NewRepository(db), dir, execSvc)
	shopSvc := shopping.NewService(ordSvc, recSvc, ingSvc, pantrySvc)

	return shopSvc, ordSvc, recSvc, ingSvc, pantrySvc
}

func TestGenerateConsolidatesOrdersSubtractsPantryAndSuggestsPacks(t *testing.T) {
	shopSvc, ordSvc, recSvc, ingSvc, pantrySvc := setupShoppingEnv(t)
	ctx := context.Background()

	// Mantequilla: barra de 500 g a $18.000 COP
	mant, err := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre:         "Mantequilla",
		UnidadBase:     "g",
		PrecioCompra:   18000,
		CantidadCompra: 500,
		UnidadCompra:   "g",
		Proveedor:      "Lácteos Sur",
	})
	if err != nil {
		t.Fatalf("Create ingredient: %v", err)
	}
	mantID := int64(mant.ID)

	// Receta que usa 750 g de Mantequilla
	torta, err := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Ponqué",
		Clasificacion:     "pasteleria",
		RendimientoBase:   10,
		UnidadRendimiento: "porciones",
		Ingredientes:      []recipe.RecipeIngredient{{IngredienteID: mantID, Cantidad: 750, Unidad: "g"}},
	})
	if err != nil {
		t.Fatalf("Create recipe: %v", err)
	}

	// Dos pedidos (total requerido = 1500 g)
	ord1, _ := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre: "Cliente 1",
		Items:         []order.OrderItem{{Tipo: order.ItemTipoReceta, RecetaID: &torta.ID, Nombre: torta.Nombre, Factor: 1, Cantidad: 10, Unidad: "porciones", SubtotalCOP: 60000}},
	})
	ord2, _ := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre: "Cliente 2",
		Items:         []order.OrderItem{{Tipo: order.ItemTipoReceta, RecetaID: &torta.ID, Nombre: torta.Nombre, Factor: 1, Cantidad: 10, Unidad: "porciones", SubtotalCOP: 60000}},
	})

	// En despensa hay 250 g => faltante = 1250 g => 3 paquetes de 500 g => $54.000 COP
	_, err = pantrySvc.Create(ctx, pantry.CreateInput{
		IngredienteID: &mantID,
		Nombre:        "Mantequilla",
		Categoria:     "lacteos",
		Cantidad:      250,
		Unidad:        "g",
	})
	if err != nil {
		t.Fatalf("Create pantry: %v", err)
	}

	res, err := shopSvc.Generate(ctx, shopping.GenerateInput{
		OrderIDs: []int64{ord1.ID, ord2.ID},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if res.TotalItems != 1 || res.PresupuestoEstimadoCOP != 54000 {
		t.Fatalf("unexpected summary: total=%d budget=%v", res.TotalItems, res.PresupuestoEstimadoCOP)
	}
	it := res.Items[0]
	if it.Requerido != 1500 || it.EnDespensa != 250 || it.Faltante != 1250 {
		t.Fatalf("unexpected quantities: req=%v pantry=%v miss=%v", it.Requerido, it.EnDespensa, it.Faltante)
	}
	if !it.TienePresentacion || it.PaquetesSugeridos != 3 || it.CantidadSugeridaCompra != 1500 || it.CostoEstimadoCOP != 54000 {
		t.Fatalf("unexpected pack suggestion: %+v", it)
	}
}

func TestGenerateIncludesLowStockPantryItemsWhenRequested(t *testing.T) {
	shopSvc, _, _, _, pantrySvc := setupShoppingEnv(t)
	ctx := context.Background()

	_, err := pantrySvc.Create(ctx, pantry.CreateInput{
		Nombre:       "Azúcar glass",
		Categoria:    "reposteria",
		Cantidad:     100,
		Unidad:       "g",
		PuntoReorden: 500,
	})
	if err != nil {
		t.Fatalf("Create pantry: %v", err)
	}

	resOff, err := shopSvc.Generate(ctx, shopping.GenerateInput{IncludeLowStock: false})
	if err != nil {
		t.Fatalf("Generate off: %v", err)
	}
	if len(resOff.Items) != 0 {
		t.Fatalf("expected 0 items when IncludeLowStock=false, got %d", len(resOff.Items))
	}

	resOn, err := shopSvc.Generate(ctx, shopping.GenerateInput{IncludeLowStock: true})
	if err != nil {
		t.Fatalf("Generate on: %v", err)
	}
	if len(resOn.Items) != 1 || resOn.Items[0].Faltante != 400 {
		t.Fatalf("expected 1 low-stock item with missing 400, got %+v", resOn.Items)
	}
}

func TestPurchaseAddsToPantryAndUpdatesIngredientPriceHistory(t *testing.T) {
	shopSvc, _, _, ingSvc, pantrySvc := setupShoppingEnv(t)
	ctx := context.Background()

	mant, _ := ingSvc.Create(ctx, ingredient.CreateInput{
		Nombre:         "Mantequilla",
		UnidadBase:     "g",
		PrecioCompra:   18000,
		CantidadCompra: 500,
		UnidadCompra:   "g",
	})
	mantID := int64(mant.ID)

	// Sin registro previo en despensa: compra 1500 g (3 paquetes) por $60.000 ($20.000 c/u)
	precioTotal := 60000.0
	paquetes := 3.0
	out, err := shopSvc.RecordPurchase(ctx, shopping.PurchaseInput{
		IngredienteID:     &mantID,
		Nombre:            "Mantequilla",
		CantidadComprada:  1500,
		Unidad:            "g",
		PrecioTotalCOP:    &precioTotal,
		ActualizarPrecio:  true,
		PaquetesComprados: &paquetes,
		Proveedor:         "Mercado Central",
	})
	if err != nil {
		t.Fatalf("RecordPurchase 1: %v", err)
	}
	if out.PantryItem == nil || out.PantryItem.Cantidad != 1500 {
		t.Fatalf("expected pantry created with 1500 g, got %+v", out.PantryItem)
	}
	if !out.PriceUpdated || out.Ingredient == nil || out.Ingredient.PrecioCompra != 20000 {
		t.Fatalf("expected ingredient price updated to 20000/pack, got %+v", out.Ingredient)
	}

	// Segunda compra de 500 g debe sumar sobre el registro existente => 2000 g
	out2, err := shopSvc.RecordPurchase(ctx, shopping.PurchaseInput{
		IngredienteID:    &mantID,
		Nombre:           "Mantequilla",
		CantidadComprada: 500,
		Unidad:           "g",
	})
	if err != nil {
		t.Fatalf("RecordPurchase 2: %v", err)
	}
	if out2.PantryItem.Cantidad != 2000 {
		t.Fatalf("expected pantry summed to 2000 g, got %v", out2.PantryItem.Cantidad)
	}

	// Verificar historial de precios tiene 2 entradas
	hist, err := ingSvc.ListPriceHistory(ctx, mantID, 10)
	if err != nil {
		t.Fatalf("ListPriceHistory: %v", err)
	}
	if len(hist) != 2 {
		t.Fatalf("expected 2 price history records, got %d", len(hist))
	}

	// Verificar solo existe 1 registro en despensa
	pList, _ := pantrySvc.List(ctx, pantry.ListParams{})
	if len(pList) != 1 {
		t.Fatalf("expected 1 pantry item, got %d", len(pList))
	}
}
