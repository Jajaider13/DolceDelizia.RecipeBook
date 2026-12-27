package finance_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"DolceDelizia.RecipeBook/internal/costing"
	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/execution"
	"DolceDelizia.RecipeBook/internal/finance"
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/order"
	"DolceDelizia.RecipeBook/internal/recipe"
)

func setupFinanceEnv(t *testing.T) (*sql.DB, *finance.Service, *order.Service, *costing.Service) {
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
	costSvc := costing.NewService(costing.NewRepository(db), recSvc, ingSvc)
	execSvc := execution.NewService(execution.NewRepository(db), recSvc)
	ordSvc := order.NewService(order.NewRepository(db), dir, execSvc)
	finSvc := finance.NewService(finance.NewRepository(db), costSvc)
	return db, finSvc, ordSvc, costSvc
}

func TestExpensesCreateListAndDelete(t *testing.T) {
	_, finSvc, _, _ := setupFinanceEnv(t)
	ctx := context.Background()

	if _, err := finSvc.CreateExpense(ctx, finance.CreateExpenseInput{
		Fecha:     "2027-04-05",
		Concepto:  "Invalido",
		Categoria: finance.CatInsumos,
		MontoCOP:  0,
	}); !errors.Is(err, finance.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for zero amount, got %v", err)
	}

	exp1, err := finSvc.CreateExpense(ctx, finance.CreateExpenseInput{
		Fecha:     "2027-04-05",
		Concepto:  "Luz taller",
		Categoria: finance.CatServicios,
		MontoCOP:  120000,
		EsFijo:    true,
	})
	if err != nil {
		t.Fatalf("CreateExpense 1: %v", err)
	}
	_, err = finSvc.CreateExpense(ctx, finance.CreateExpenseInput{
		Fecha:     "2027-04-12",
		Concepto:  "Cajas torta",
		Categoria: finance.CatEmpaques,
		MontoCOP:  45000,
		EsFijo:    false,
	})
	if err != nil {
		t.Fatalf("CreateExpense 2: %v", err)
	}

	list, err := finSvc.ListExpenses(ctx, finance.ListExpensesParams{Month: "2027-04"})
	if err != nil {
		t.Fatalf("ListExpenses: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 expenses, got %d", len(list))
	}

	if err := finSvc.DeleteExpense(ctx, exp1.ID); err != nil {
		t.Fatalf("DeleteExpense: %v", err)
	}
	after, _ := finSvc.ListExpenses(ctx, finance.ListExpensesParams{Month: "2027-04"})
	if len(after) != 1 {
		t.Fatalf("expected 1 expense after delete, got %d", len(after))
	}
}

func TestMonthlySummaryBreakEvenAndGrowthFund(t *testing.T) {
	db, finSvc, ordSvc, costSvc := setupFinanceEnv(t)
	ctx := context.Background()

	_, err := costSvc.SaveConfig(ctx, costing.Config{
		ModoServicios:        costing.ModoServiciosDetallado,
		GastosFijosMensuales: 300000,
		HorasProductivasMes:  100,
		CrecimientoPct:       10,
		MargenGananciaPct:    30,
	})
	if err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	ord1, _ := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre: "Cliente A",
		Estado:        order.StatusEntregado,
		FechaEntrega:  "2027-04-10",
		Items:         []order.OrderItem{{Tipo: order.ItemTipoLibre, Nombre: "Torta A", Cantidad: 1, Unidad: "ud", CostoOperativoCOP: 50000, SubtotalCOP: 100000}},
	})
	ord2, _ := ordSvc.Create(ctx, order.CreateInput{
		ClienteNombre: "Cliente B",
		Estado:        order.StatusConfirmado,
		FechaEntrega:  "2027-04-20",
		Items:         []order.OrderItem{{Tipo: order.ItemTipoLibre, Nombre: "Torta B", Cantidad: 1, Unidad: "ud", CostoOperativoCOP: 50000, SubtotalCOP: 100000}},
	})

	_, _ = ordSvc.AddPayment(ctx, ord1.ID, order.AddPaymentInput{MontoCOP: 100000, Metodo: order.PaymentNequi})
	_, _ = ordSvc.AddPayment(ctx, ord2.ID, order.AddPaymentInput{MontoCOP: 60000, Metodo: order.PaymentEfectivo})

	// Ubicar pagado_at exactamente en 2027-04 para probar el mes objetivo.
	if _, err := db.ExecContext(ctx, `UPDATE pedido_pagos SET pagado_at = '2027-04-15T12:00:00Z'`); err != nil {
		t.Fatalf("update pagado_at: %v", err)
	}

	_, _ = finSvc.CreateExpense(ctx, finance.CreateExpenseInput{
		Fecha:     "2027-04-08",
		Concepto:  "Harina y chocolate",
		Categoria: finance.CatInsumos,
		MontoCOP:  40000,
		EsFijo:    false,
	})
	_, _ = finSvc.CreateExpense(ctx, finance.CreateExpenseInput{
		Fecha:     "2027-04-18",
		Concepto:  "Molde nuevo 24cm",
		Categoria: finance.CatEquipos,
		MontoCOP:  10000,
		EsFijo:    false,
	})

	sum, err := finSvc.MonthlySummary(ctx, "2027-04")
	if err != nil {
		t.Fatalf("MonthlySummary: %v", err)
	}

	if sum.IngresosCobradosCOP != 160000 || sum.VentasTotalesCOP != 200000 || sum.GastosTotalesCOP != 50000 || sum.FlujoNetoCajaCOP != 110000 {
		t.Fatalf("unexpected headline numbers: %+v", sum)
	}
	if sum.PorMetodo["nequi"] != 100000 || sum.PorMetodo["efectivo"] != 60000 {
		t.Fatalf("unexpected payment breakdown: %+v", sum.PorMetodo)
	}
	if sum.PuntoEquilibrio.GastosFijosObjetivoCOP != 300000 || sum.PuntoEquilibrio.MargenContribucionPct != 50 || sum.PuntoEquilibrio.VentasEquilibrioCOP != 600000 || sum.PuntoEquilibrio.PedidosEquilibrio != 6 || sum.PuntoEquilibrio.FaltanteCOP != 400000 {
		t.Fatalf("unexpected break-even: %+v", sum.PuntoEquilibrio)
	}
	if sum.FondoCrecimiento.AportadoMesCOP != 16000 || sum.FondoCrecimiento.InvertidoEquiposTotalCOP != 10000 || sum.FondoCrecimiento.DisponibleEstimadoCOP != 6000 {
		t.Fatalf("unexpected growth fund: %+v", sum.FondoCrecimiento)
	}
	if len(sum.Tendencia6M) != 6 || sum.Tendencia6M[5].Month != "2027-04" {
		t.Fatalf("unexpected 6m trend: %+v", sum.Tendencia6M)
	}
}
