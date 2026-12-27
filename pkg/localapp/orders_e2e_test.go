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

func TestOrdersLifecycleEndToEnd(t *testing.T) {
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

	ing := doJSON(http.MethodPost, "/api/v1/ingredients", map[string]any{
		"nombre": "Harina", "unidad_base": "g", "precio_compra": 10000, "cantidad_compra": 1000, "unidad_compra": "g",
	}, http.StatusCreated)
	ingID := int64(ing["id"].(float64))

	rec := doJSON(http.MethodPost, "/api/v1/recipes", map[string]any{
		"nombre": "Torta Vainilla", "clasificacion": "pasteleria", "rendimiento_base": 12, "unidad_rendimiento": "porciones",
		"ingredientes": []map[string]any{{"ingrediente_id": ingID, "cantidad": 500, "unidad": "g"}},
	}, http.StatusCreated)
	recID := int64(rec["id"].(float64))

	// Crear pedido multi-ítem
	ord := doJSON(http.MethodPost, "/api/v1/orders", map[string]any{
		"cliente_nombre": "Ana María",
		"fecha_entrega":  "2027-03-10",
		"hora_entrega":   "14:00",
		"tipo_entrega":   "domicilio",
		"items": []map[string]any{
			{"tipo": "receta", "receta_id": recID, "nombre": "Torta Vainilla", "factor": 1, "cantidad": 12, "unidad": "porciones", "costo_operativo_cop": 30000, "subtotal_cop": 70000},
			{"tipo": "libre", "nombre": "Domicilio", "cantidad": 1, "unidad": "ud", "costo_operativo_cop": 10000, "subtotal_cop": 10000},
		},
	}, http.StatusCreated)
	ordID := int64(ord["id"].(float64))
	if ord["total_cop"].(float64) != 80000 || ord["saldo_pendiente_cop"].(float64) != 80000 {
		t.Fatalf("unexpected totals: %+v", ord)
	}

	// Registrar abono Nequi
	afterPay := doJSON(http.MethodPost, fmt.Sprintf("/api/v1/orders/%d/payments", ordID), map[string]any{
		"monto_cop": 40000, "metodo": "nequi", "referencia": "NQ-01",
	}, http.StatusCreated)
	if afterPay["saldo_pendiente_cop"].(float64) != 40000 || afterPay["estado_pago"] != "parcial" {
		t.Fatalf("unexpected payment summary: %+v", afterPay)
	}

	// Iniciar producción desde el ítem receta
	items := afterPay["items"].([]any)
	firstItemID := int64(items[0].(map[string]any)["id"].(float64))
	inProd := doJSON(http.MethodPost, fmt.Sprintf("/api/v1/orders/%d/items/%d/start-production", ordID, firstItemID), nil, http.StatusOK)
	if inProd["estado"] != "en_produccion" {
		t.Fatalf("expected en_produccion, got %v", inProd["estado"])
	}
}
