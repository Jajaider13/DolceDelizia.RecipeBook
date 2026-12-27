package localapp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"DolceDelizia.RecipeBook/pkg/localapp"
)

func TestFinanceEndToEndFlow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	srv, err := localapp.Start(ctx, localapp.Options{
		DataDir:               t.TempDir(),
		Addr:                  "127.0.0.1:0",
		ReleaseMode:           true,
		DisableTrendsAutoSync: true,
		DisableFileLogging:    true,
	})
	if err != nil {
		t.Fatalf("localapp.Start: %v", err)
	}
	defer func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutCancel()
		_ = srv.Shutdown(shutCtx)
	}()

	client := &http.Client{Timeout: 5 * time.Second}
	doJSON := func(method, path string, body any, wantStatus int) map[string]any {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req, _ := http.NewRequestWithContext(ctx, method, srv.BaseURL()+path, &buf)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != wantStatus {
			t.Fatalf("%s %s status=%d want=%d", method, path, resp.StatusCode, wantStatus)
		}
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return out
	}

	month := time.Now().Format("2006-01")
	today := time.Now().Format("2006-01-02")

	// Registrar gasto fijo y variable
	exp := doJSON(http.MethodPost, "/api/v1/finance/expenses", map[string]any{
		"fecha":     today,
		"concepto":  "Servicios taller",
		"categoria": "servicios",
		"monto_cop": 150000,
		"es_fijo":   true,
	}, http.StatusCreated)
	expID := int64(exp["id"].(float64))

	// Crear pedido + pago en el mes actual
	ord := doJSON(http.MethodPost, "/api/v1/orders", map[string]any{
		"cliente_nombre": "Paula",
		"fecha_entrega":  today,
		"items": []map[string]any{
			{"tipo": "libre", "nombre": "Torta", "cantidad": 1, "unidad": "ud", "costo_operativo_cop": 40000, "subtotal_cop": 100000},
		},
	}, http.StatusCreated)
	ordID := int64(ord["id"].(float64))

	doJSON(http.MethodPost, fmt.Sprintf("/api/v1/orders/%d/payments", ordID), map[string]any{
		"monto_cop": 100000, "metodo": "nequi",
	}, http.StatusCreated)

	// Consultar resumen mensual
	sum := doJSON(http.MethodGet, "/api/v1/finance/summary?month="+month, nil, http.StatusOK)
	if sum["ingresos_cobrados_cop"].(float64) != 100000 || sum["gastos_totales_cop"].(float64) != 150000 {
		t.Fatalf("unexpected finance summary: %+v", sum)
	}

	// Eliminar gasto
	req, _ := http.NewRequestWithContext(ctx, http.MethodDelete, fmt.Sprintf("%s/api/v1/finance/expenses/%d", srv.BaseURL(), expID), nil)
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE expense failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()
}
