package order_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/execution"
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/order"
	"DolceDelizia.RecipeBook/internal/recipe"
)

func setupOrderEnv(t *testing.T) (*order.Service, *recipe.Service, *ingredient.Service, string) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	imagesDir := filepath.Join(dir, "images")
	_ = os.MkdirAll(imagesDir, 0o755)

	db, err := database.OpenSQLite(ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ingSvc := ingredient.NewService(ingredient.NewRepository(db))
	recSvc := recipe.NewService(recipe.NewRepository(db), imagesDir)
	execSvc := execution.NewService(execution.NewRepository(db), recSvc)
	ordSvc := order.NewService(order.NewRepository(db), imagesDir, execSvc)
	return ordSvc, recSvc, ingSvc, imagesDir
}

func makeTinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 150, G: 80, B: 200, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return buf.Bytes()
}

func TestCreateMultiItemOrderComputesTotalsAndCode(t *testing.T) {
	ordSvc, recSvc, ingSvc, _ := setupOrderEnv(t)
	ctx := context.Background()

	harina, _ := ingSvc.Create(ctx, ingredient.CreateInput{Nombre: "Harina", UnidadBase: "g"})
	torta, _ := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Torta Red Velvet",
		Clasificacion:     "pasteleria",
		RendimientoBase:   15,
		UnidadRendimiento: "porciones",
		Ingredientes:      []recipe.RecipeIngredient{{IngredienteID: int64(harina.ID), Cantidad: 500, Unidad: "g"}},
	})

	created, err := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre:    "Laura Gómez",
		ClienteTelefono:  "3001234567",
		FechaEntrega:     "2027-01-10",
		HoraEntrega:      "15:00",
		TipoEntrega:      order.DeliveryDomicilio,
		DireccionEntrega: "Calle 10 # 20-30",
		Tematica:         "Flores pastel",
		Dedicatoria:      "Feliz Cumple Mamá",
		DescuentoCOP:     5000,
		Items: []order.OrderItem{
			{
				Tipo:              order.ItemTipoReceta,
				RecetaID:          &torta.ID,
				Nombre:            torta.Nombre,
				Factor:            1,
				Cantidad:          15,
				Unidad:            "porciones",
				CostoOperativoCOP: 45000,
				SubtotalCOP:       80000,
			},
			{
				Tipo:              order.ItemTipoLibre,
				Nombre:            "Domicilio",
				Cantidad:          1,
				Unidad:            "ud",
				CostoOperativoCOP: 10000,
				PrecioUnitarioCOP: 10000,
				SubtotalCOP:       10000,
			},
		},
	})
	if err != nil {
		t.Fatalf("Create order: %v", err)
	}
	if created.Codigo != "PED-0001" {
		t.Fatalf("expected PED-0001, got %s", created.Codigo)
	}
	if created.SubtotalCOP != 90000 || created.TotalCOP != 85000 || created.CostoEstimadoCOP != 55000 || created.GananciaEstimadaCOP != 30000 {
		t.Fatalf("unexpected totals: %+v", created)
	}
	if created.TotalPagadoCOP != 0 || created.SaldoPendienteCOP != 85000 || created.EstadoPago != order.PaymentStatusPendiente {
		t.Fatalf("unexpected payment state: pagado=%v saldo=%v estado=%s", created.TotalPagadoCOP, created.SaldoPendienteCOP, created.EstadoPago)
	}
}

func TestOrderPaymentsUpdateBalanceAndStatus(t *testing.T) {
	ordSvc, _, _, _ := setupOrderEnv(t)
	ctx := context.Background()

	ord, err := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre: "Camila Ruiz",
		Items: []order.OrderItem{
			{Tipo: order.ItemTipoLibre, Nombre: "Caja Cupcakes x12", Cantidad: 1, Unidad: "ud", SubtotalCOP: 85000, CostoOperativoCOP: 40000},
		},
	})
	if err != nil {
		t.Fatalf("Create order: %v", err)
	}

	// Rechazar monto <= 0
	if _, err := ordSvc.AddPayment(ctx, ord.ID, order.AddPaymentInput{MontoCOP: 0, Metodo: order.PaymentNequi}); !errors.Is(err, order.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for zero payment, got %v", err)
	}

	// Primer abono Nequi $40.000 => parcial
	updated, err := ordSvc.AddPayment(ctx, ord.ID, order.AddPaymentInput{
		MontoCOP:   40000,
		Metodo:     order.PaymentNequi,
		Referencia: "NEQ-123",
	})
	if err != nil {
		t.Fatalf("AddPayment 1: %v", err)
	}
	if updated.TotalPagadoCOP != 40000 || updated.SaldoPendienteCOP != 45000 || updated.EstadoPago != order.PaymentStatusParcial {
		t.Fatalf("unexpected partial payment state: %+v", updated)
	}

	// Segundo pago Efectivo $45.000 => pagado
	updated, err = ordSvc.AddPayment(ctx, ord.ID, order.AddPaymentInput{
		MontoCOP: 45000,
		Metodo:   order.PaymentEfectivo,
	})
	if err != nil {
		t.Fatalf("AddPayment 2: %v", err)
	}
	if updated.TotalPagadoCOP != 85000 || updated.SaldoPendienteCOP != 0 || updated.EstadoPago != order.PaymentStatusPagado {
		t.Fatalf("unexpected paid state: %+v", updated)
	}

	// Eliminar un pago recalcula saldo
	payID := updated.Pagos[0].ID
	afterDel, err := ordSvc.DeletePayment(ctx, ord.ID, payID)
	if err != nil {
		t.Fatalf("DeletePayment: %v", err)
	}
	if afterDel.EstadoPago != order.PaymentStatusParcial || afterDel.SaldoPendienteCOP == 0 {
		t.Fatalf("expected partial balance after deleting payment, got %+v", afterDel)
	}
}

func TestStartProductionFromOrderItem(t *testing.T) {
	ordSvc, recSvc, ingSvc, _ := setupOrderEnv(t)
	ctx := context.Background()

	harina, _ := ingSvc.Create(ctx, ingredient.CreateInput{Nombre: "Harina", UnidadBase: "g"})
	torta, _ := recSvc.Create(ctx, recipe.CreateInput{
		Nombre:            "Cheesecake",
		Clasificacion:     "pasteleria",
		RendimientoBase:   10,
		UnidadRendimiento: "porciones",
		Ingredientes:      []recipe.RecipeIngredient{{IngredienteID: int64(harina.ID), Cantidad: 200, Unidad: "g"}},
	})

	ord, err := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre: "Sofía",
		Estado:        order.StatusConfirmado,
		Items: []order.OrderItem{
			{Tipo: order.ItemTipoReceta, RecetaID: &torta.ID, Nombre: torta.Nombre, Factor: 1.5, Cantidad: 15, Unidad: "porciones", SubtotalCOP: 90000},
		},
	})
	if err != nil {
		t.Fatalf("Create order: %v", err)
	}

	itemID := ord.Items[0].ID
	updated, err := ordSvc.StartItemProduction(ctx, ord.ID, itemID)
	if err != nil {
		t.Fatalf("StartItemProduction: %v", err)
	}
	if updated.Estado != order.StatusEnProduccion {
		t.Fatalf("expected en_produccion, got %s", updated.Estado)
	}
	if updated.Items[0].EjecucionID == nil || *updated.Items[0].EjecucionID <= 0 {
		t.Fatalf("expected ejecucion_id linked on item")
	}

	// Segundo intento debe fallar con ErrAlreadyInProduction
	if _, err := ordSvc.StartItemProduction(ctx, ord.ID, itemID); !errors.Is(err, order.ErrAlreadyInProduction) {
		t.Fatalf("expected ErrAlreadyInProduction, got %v", err)
	}
}

func TestOrderImageUploadAndDeleteAndFilters(t *testing.T) {
	ordSvc, _, _, imagesDir := setupOrderEnv(t)
	ctx := context.Background()

	ord, err := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre: "Valentina",
		FechaEntrega:  "2027-02-14",
		Tematica:      "San Valentín",
		Items: []order.OrderItem{
			{Tipo: order.ItemTipoLibre, Nombre: "Box Fresas", Cantidad: 1, Unidad: "ud", SubtotalCOP: 45000},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	withImg, err := ordSvc.SaveImage(ctx, ord.ID, makeTinyPNG(t))
	if err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	if withImg.ImagenReferenciaURL == "" {
		t.Fatalf("expected imagen_referencia_url")
	}
	if _, err := os.Stat(filepath.Join(imagesDir, withImg.ImagenReferenciaPath)); err != nil {
		t.Fatalf("expected image file on disk: %v", err)
	}

	noImg, err := ordSvc.DeleteImage(ctx, ord.ID)
	if err != nil {
		t.Fatalf("DeleteImage: %v", err)
	}
	if noImg.ImagenReferenciaURL != "" {
		t.Fatalf("expected empty imagen_referencia_url after delete")
	}

	// Filtros
	list, err := ordSvc.List(ctx, order.ListParams{
		FromDate: "2027-02-01",
		ToDate:   "2027-02-28",
		Query:    "valentín",
	})
	if err != nil {
		t.Fatalf("List filtered: %v", err)
	}
	if len(list) != 1 || list[0].ID != ord.ID {
		t.Fatalf("expected 1 filtered order, got %d", len(list))
	}
}
