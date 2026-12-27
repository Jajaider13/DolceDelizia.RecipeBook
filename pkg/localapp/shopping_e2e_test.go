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

func TestShoppingEndToEndFlow(t *testing.T) {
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
		"nombre": "Mantequilla", "unidad_base": "g", "precio_compra": 18000, "cantidad_compra": 500, "unidad_compra": "g",
	}, http.StatusCreated)
	ingID := int64(ing["id"].(float64))

	rec := doJSON(http.MethodPost, "/api/v1/recipes", map[string]any{
		"nombre": "Torta", "clasificacion": "pasteleria", "rendimiento_base": 10, "unidad_rendimiento": "porciones",
		"ingredientes": []map[string]any{{"ingrediente_id": ingID, "cantidad": 1200, "unidad": "g"}},
	}, http.StatusCreated)
	recID := int64(rec["id"].(float64))

	ord := doJSON(http.MethodPost, "/api/v1/orders", map[string]any{
		"cliente_nombre": "María",
		"items": []map[string]any{
			{"tipo": "receta", "receta_id": recID, "nombre": "Torta", "factor": 1, "cantidad": 10, "unidad": "porciones", "subtotal_cop": 70000},
		},
	}, http.StatusCreated)
	ordID := int64(ord["id"].(float64))

	// Generar lista de compras => 1200 g => 3 paquetes de 500 g => $54.000
	gen := doJSON(http.MethodPost, "/api/v1/shopping/generate", map[string]any{
		"order_ids":         []int64{ordID},
		"include_low_stock": false,
	}, http.StatusOK)
	if gen["presupuesto_estimado_cop"].(float64) != 54000 {
		t.Fatalf("expected budget 54000, got %v", gen["presupuesto_estimado_cop"])
	}

	// Marcar comprado (3 paquetes = 1500 g por $60.000) actualizando precio
	pur := doJSON(http.MethodPost, "/api/v1/shopping/purchase", map[string]any{
		"ingrediente_id":     ingID,
		"nombre":             "Mantequilla",
		"cantidad_comprada":  1500,
		"unidad":             "g",
		"precio_total_cop":   60000,
		"actualizar_precio":  true,
		"paquetes_comprados": 3,
	}, http.StatusOK)
	if pur["price_updated"] != true {
		t.Fatalf("expected price_updated=true, got %+v", pur)
	}

	// Confirmar historial de precios ahora tiene 2 entradas
	hist := doJSON(http.MethodGet, fmt.Sprintf("/api/v1/ingredients/%d/price-history", ingID), nil, http.StatusOK)
	if len(hist["data"].([]any)) != 2 {
		t.Fatalf("expected 2 price history records, got %v", hist["data"])
	}
}
