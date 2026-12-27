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

func TestCostingAndExecutionSnapshotEndToEnd(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	srv, err := localapp.Start(ctx, localapp.Options{
		DataDir:               t.TempDir(),
		Addr:                  "127.0.0.1:0",
		ReleaseMode:           true,
		DisableTrendsAutoSync: true,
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
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatalf("marshal %s %s: %v", method, path, err)
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, srv.BaseURL()+path, &buf)
		if err != nil {
			t.Fatalf("new req: %v", err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", method, path, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != wantStatus {
			t.Fatalf("%s %s status=%d want=%d", method, path, resp.StatusCode, wantStatus)
		}
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return out
	}

	// 1. Crear ingrediente con precio y actualizar para generar historial
	ing := doJSON(http.MethodPost, "/api/v1/ingredients", map[string]any{
		"nombre":          "Mantequilla",
		"unidad_base":     "g",
		"tipo":            "materia_prima",
		"precio_compra":   20000,
		"cantidad_compra": 500,
		"unidad_compra":   "g",
	}, http.StatusCreated)
	ingID := int64(ing["id"].(float64))

	doJSON(http.MethodPatch, fmt.Sprintf("/api/v1/ingredients/%d", ingID), map[string]any{
		"precio_compra": 25000,
		"precio_notas":  "Subió precio",
	}, http.StatusOK)

	hist := doJSON(http.MethodGet, fmt.Sprintf("/api/v1/ingredients/%d/price-history", ingID), nil, http.StatusOK)
	if len(hist["data"].([]any)) != 2 {
		t.Fatalf("expected 2 price history records, got %v", hist["data"])
	}

	// 2. Guardar configuración global COP
	doJSON(http.MethodPut, "/api/v1/costs/config", map[string]any{
		"tarifa_hora_trabajo":      12000,
		"modo_servicios":           "porcentaje",
		"servicios_pct":            10,
		"crecimiento_pct":          10,
		"margen_ganancia_pct":      30,
		"margen_minimo_alerta_pct": 20,
		"redondeo_cop":             500,
	}, http.StatusOK)

	// 3. Crear receta con tiempos, extra y precio fijado
	rec := doJSON(http.MethodPost, "/api/v1/recipes", map[string]any{
		"nombre":              "Ponqué Mantequilla",
		"clasificacion":       "pasteleria",
		"rendimiento_base":    10,
		"unidad_rendimiento":  "porciones",
		"tiempo_activo_min":   60,
		"precio_venta_fijado": 50000,
		"ingredientes": []map[string]any{
			{"ingrediente_id": ingID, "cantidad": 400, "unidad": "g"},
		},
		"costos_extra": []map[string]any{
			{"nombre": "Caja", "categoria": "empaque", "monto": 4000, "es_escalable": false},
		},
	}, http.StatusCreated)
	recID := int64(rec["id"].(float64))

	// 4. Calcular costo con extra puntual
	calc := doJSON(http.MethodPost, fmt.Sprintf("/api/v1/costs/recipes/%d/calculate", recID), map[string]any{
		"extras_puntuales": []map[string]any{
			{"nombre": "Topper", "categoria": "decoracion", "monto": 6000, "es_estimado": true},
		},
	}, http.StatusOK)
	if calc["costo_materia_prima"].(float64) != 20000 {
		t.Fatalf("expected materia prima 20000, got %v", calc["costo_materia_prima"])
	}
	if calc["costo_extras"].(float64) != 10000 {
		t.Fatalf("expected extras 10000, got %v", calc["costo_extras"])
	}

	// 5. Overview
	ov := doJSON(http.MethodGet, "/api/v1/costs/overview", nil, http.StatusOK)
	if ov["configurado"] != true {
		t.Fatalf("expected overview configurado=true")
	}

	// 6. Iniciar y completar ejecución verificando costo_snapshot teórico vs real
	ex := doJSON(http.MethodPost, fmt.Sprintf("/api/v1/recipes/%d/executions", recID), map[string]any{
		"factor": 1,
	}, http.StatusCreated)
	exID := int64(ex["id"].(float64))
	if ex["costo_snapshot"] == nil {
		t.Fatalf("expected costo_snapshot on started execution")
	}

	finished := doJSON(http.MethodPatch, fmt.Sprintf("/api/v1/executions/%d", exID), map[string]any{
		"estado":           "completed",
		"rendimiento_real": 8,
	}, http.StatusOK)
	cs := finished["costo_snapshot"].(map[string]any)
	if cs["costo_real_por_unidad"] == nil {
		t.Fatalf("expected costo_real_por_unidad after completing execution, got %+v", cs)
	}

	// 7. Cálculo modular ("Arma tu Torta") combinando capas y tiempo de armado extra
	modular := doJSON(http.MethodPost, "/api/v1/costs/modular/calculate", map[string]any{
		"nombre":                  "Torta Modular E2E",
		"rendimiento_objetivo":    20,
		"unidad_rendimiento":      "porciones",
		"tiempo_armado_extra_min": 30,
		"componentes": []map[string]any{
			{"rol": "Bizcocho", "receta_id": recID, "factor": 1},
			{"rol": "Relleno", "receta_id": recID, "factor": 0.5},
		},
		"extras_puntuales": []map[string]any{
			{"nombre": "Topper", "categoria": "decoracion", "monto": 5000, "es_estimado": true},
		},
	}, http.StatusOK)
	if modular["costo_materia_prima"].(float64) != 30000 {
		t.Fatalf("expected modular materia prima 30000, got %v", modular["costo_materia_prima"])
	}
	comps, ok := modular["componentes"].([]any)
	if !ok || len(comps) != 2 {
		t.Fatalf("expected 2 modular componentes, got %v", modular["componentes"])
	}
}
