package recipe_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/recipe"
)

func TestRecipePanDimensionsCreateUpdateAndClear(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := database.OpenSQLite(ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()

	svc := recipe.NewService(recipe.NewRepository(db), dir)

	// Rechazar dimensiones <= 0
	bad := 0.0
	if _, err := svc.Create(ctx, recipe.CreateInput{
		Nombre:            "Invalida",
		Clasificacion:     "pasteleria",
		RendimientoBase:   10,
		UnidadRendimiento: "porciones",
		MoldeDiametroCm:   &bad,
	}); !errors.Is(err, recipe.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for zero diameter, got %v", err)
	}

	// Crear con 20 x 8 cm
	d20, h8 := 20.0, 8.0
	rec, err := svc.Create(ctx, recipe.CreateInput{
		Nombre:            "Torta 20cm",
		Clasificacion:     "pasteleria",
		RendimientoBase:   12,
		UnidadRendimiento: "porciones",
		MoldeDiametroCm:   &d20,
		MoldeAltoCm:       &h8,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if rec.MoldeDiametroCm == nil || *rec.MoldeDiametroCm != 20 || rec.MoldeAltoCm == nil || *rec.MoldeAltoCm != 8 {
		t.Fatalf("unexpected pan dims: %+v", rec)
	}

	// Actualizar a 24 x 10 cm
	d24, h10 := 24.0, 10.0
	upd, err := svc.Update(ctx, rec.ID, recipe.UpdateInput{
		MoldeDiametroCm: recipe.NullableFloat{Set: true, Value: &d24},
		MoldeAltoCm:     recipe.NullableFloat{Set: true, Value: &h10},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if upd.MoldeDiametroCm == nil || *upd.MoldeDiametroCm != 24 || upd.MoldeAltoCm == nil || *upd.MoldeAltoCm != 10 {
		t.Fatalf("expected 24x10, got %+v", upd)
	}

	// Limpiar a null
	cleared, err := svc.Update(ctx, rec.ID, recipe.UpdateInput{
		MoldeDiametroCm: recipe.NullableFloat{Set: true, Value: nil},
		MoldeAltoCm:     recipe.NullableFloat{Set: true, Value: nil},
	})
	if err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if cleared.MoldeDiametroCm != nil || cleared.MoldeAltoCm != nil {
		t.Fatalf("expected nil pan dims after clear, got %+v", cleared)
	}
}
