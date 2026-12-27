package client_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"DolceDelizia.RecipeBook/internal/client"
	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/order"
)

func setupClientTest(t *testing.T) (*client.Service, *order.Service) {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	clientSvc := client.NewService(client.NewRepository(db))
	orderSvc := order.NewService(order.NewRepository(db), t.TempDir(), nil)
	return clientSvc, orderSvc
}

func TestNextOccurrenceTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		mes      int
		dia      int
		ref      time.Time
		wantDate string
		wantDays int
	}{
		{
			name:     "same day",
			mes:      12,
			dia:      27,
			ref:      time.Date(2026, 12, 27, 15, 30, 0, 0, time.UTC),
			wantDate: "2026-12-27",
			wantDays: 0,
		},
		{
			name:     "later in same year",
			mes:      12,
			dia:      31,
			ref:      time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC),
			wantDate: "2026-12-31",
			wantDays: 4,
		},
		{
			name:     "year wrap-around dec to jan",
			mes:      1,
			dia:      5,
			ref:      time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC),
			wantDate: "2027-01-05",
			wantDays: 9,
		},
		{
			name:     "feb 29 on non-leap year maps to feb 28",
			mes:      2,
			dia:      29,
			ref:      time.Date(2026, 2, 20, 0, 0, 0, 0, time.UTC),
			wantDate: "2026-02-28",
			wantDays: 8,
		},
		{
			name:     "feb 29 on leap year stays feb 29",
			mes:      2,
			dia:      29,
			ref:      time.Date(2028, 2, 20, 0, 0, 0, 0, time.UTC),
			wantDate: "2028-02-29",
			wantDays: 9,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotDate, gotDays := client.NextOccurrence(tc.mes, tc.dia, tc.ref)
			if gotDate.Format("2006-01-02") != tc.wantDate {
				t.Fatalf("date = %s, want %s", gotDate.Format("2006-01-02"), tc.wantDate)
			}
			if gotDays != tc.wantDays {
				t.Fatalf("days = %d, want %d", gotDays, tc.wantDays)
			}
		})
	}
}

func TestClientCRUDOrderHistoryAndOnDeleteSetNull(t *testing.T) {
	ctx := context.Background()
	svc, orderSvc := setupClientTest(t)

	year1995 := 1995
	year2020 := 2020
	created, err := svc.Create(ctx, client.CreateInput{
		Nombre:    "Laura Gómez",
		Telefono:  "3001112233",
		Instagram: "@laurag",
		Direccion: "Calle 10 # 5-20",
		Alergias:  "Maní y nueces",
		Gustos:    "Frutos rojos, poco dulce",
		Notas:     "Cliente frecuente",
		FechasEspeciales: []client.SpecialDate{
			{Etiqueta: "Cumpleaños", Tipo: client.DateTipoCumpleanos, Mes: 1, Dia: 5, Anio: &year1995},
			{Etiqueta: "Cumpleaños hija Sofía", Tipo: client.DateTipoCumpleanos, Mes: 6, Dia: 14, Anio: &year2020},
		},
	})
	if err != nil {
		t.Fatalf("Create client: %v", err)
	}
	if len(created.FechasEspeciales) != 2 {
		t.Fatalf("expected 2 special dates, got %d", len(created.FechasEspeciales))
	}

	// Crear dos pedidos vinculados: uno confirmado y otro cancelado.
	cid := created.ID
	ord1, err := orderSvc.Create(ctx, order.CreateInput{
		ClienteID:     &cid,
		ClienteNombre: created.Nombre,
		Estado:        order.StatusConfirmado,
		FechaEntrega:  "2026-12-30",
		Items: []order.OrderItem{
			{Tipo: order.ItemTipoLibre, Nombre: "Torta frutos rojos", Cantidad: 1, Unidad: "ud", PrecioUnitarioCOP: 95000, SubtotalCOP: 95000},
		},
	})
	if err != nil {
		t.Fatalf("Create order 1: %v", err)
	}
	_, err = orderSvc.Create(ctx, order.CreateInput{
		ClienteID:     &cid,
		ClienteNombre: created.Nombre,
		Estado:        order.StatusCancelado,
		Items: []order.OrderItem{
			{Tipo: order.ItemTipoLibre, Nombre: "Cupcakes", Cantidad: 1, Unidad: "ud", PrecioUnitarioCOP: 40000, SubtotalCOP: 40000},
		},
	})
	if err != nil {
		t.Fatalf("Create order 2: %v", err)
	}

	// List debe agregar métricas excluyendo cancelados.
	list, err := svc.List(ctx, client.ListParams{OnlyWithAllergies: true})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 client with allergies, got %d", len(list))
	}
	if list[0].TotalPedidos != 1 || list[0].TotalCompradoCOP != 95000 {
		t.Fatalf("expected 1 active order totaling 95000, got pedidos=%d total=%.0f", list[0].TotalPedidos, list[0].TotalCompradoCOP)
	}

	// GetByID debe incluir el historial de pedidos.
	detail, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if len(detail.Pedidos) != 2 {
		t.Fatalf("expected 2 orders in client history, got %d", len(detail.Pedidos))
	}

	// Actualizar reemplazando fechas especiales en transacción.
	newDates := []client.SpecialDate{
		{Etiqueta: "Aniversario", Tipo: client.DateTipoAniversario, Mes: 1, Dia: 2},
	}
	newAllergies := "Sin lactosa"
	updated, err := svc.Update(ctx, created.ID, client.UpdateInput{
		Alergias:         &newAllergies,
		FechasEspeciales: &newDates,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Alergias != "Sin lactosa" || len(updated.FechasEspeciales) != 1 {
		t.Fatalf("unexpected updated client: %+v", updated)
	}

	// Eliminar cliente deja pedidos.cliente_id = NULL sin borrar pedidos.
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	stillOrder, err := orderSvc.GetByID(ctx, ord1.ID)
	if err != nil {
		t.Fatalf("order should still exist after client delete: %v", err)
	}
	if stillOrder.ClienteID != nil {
		t.Fatalf("expected order.ClienteID = nil after client delete, got %v", *stillOrder.ClienteID)
	}
}

func TestUpcomingRemindersSortedAndValidated(t *testing.T) {
	ctx := context.Background()
	svc, _ := setupClientTest(t)

	// Validaciones de entrada
	if _, err := svc.Create(ctx, client.CreateInput{Nombre: ""}); !errors.Is(err, client.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty name, got %v", err)
	}
	if _, err := svc.Create(ctx, client.CreateInput{
		Nombre: "Test",
		FechasEspeciales: []client.SpecialDate{
			{Etiqueta: "Mala fecha", Tipo: client.DateTipoCumpleanos, Mes: 2, Dia: 31},
		},
	}); !errors.Is(err, client.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for Feb 31, got %v", err)
	}

	year1990 := 1990
	_, err := svc.Create(ctx, client.CreateInput{
		Nombre:   "Ana",
		Telefono: "3000001111",
		Alergias: "Gluten",
		FechasEspeciales: []client.SpecialDate{
			{Etiqueta: "Cumpleaños Ana", Tipo: client.DateTipoCumpleanos, Mes: 1, Dia: 10, Anio: &year1990},
			{Etiqueta: "Lejano", Tipo: client.DateTipoOtro, Mes: 8, Dia: 15},
		},
	})
	if err != nil {
		t.Fatalf("Create Ana: %v", err)
	}

	_, err = svc.Create(ctx, client.CreateInput{
		Nombre:   "Beatriz",
		Telefono: "3000002222",
		FechasEspeciales: []client.SpecialDate{
			{Etiqueta: "Cumpleaños hoy", Tipo: client.DateTipoCumpleanos, Mes: 12, Dia: 27},
		},
	})
	if err != nil {
		t.Fatalf("Create Beatriz: %v", err)
	}

	ref := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	reminders, err := svc.UpcomingReminders(ctx, 30, ref)
	if err != nil {
		t.Fatalf("UpcomingReminders: %v", err)
	}
	if len(reminders) != 2 {
		t.Fatalf("expected 2 reminders within 30 days, got %d", len(reminders))
	}
	if reminders[0].ClienteNombre != "Beatriz" || reminders[0].DiasRestantes != 0 {
		t.Fatalf("expected Beatriz first with 0 days, got %+v", reminders[0])
	}
	if reminders[1].ClienteNombre != "Ana" || reminders[1].DiasRestantes != 14 {
		t.Fatalf("expected Ana second with 14 days, got %+v", reminders[1])
	}
	if reminders[1].AniosCumple == nil || *reminders[1].AniosCumple != 37 {
		t.Fatalf("expected Ana turning 37 in 2027, got %v", reminders[1].AniosCumple)
	}
}
