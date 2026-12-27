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

func TestClientsCRMEndToEndFlow(t *testing.T) {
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

	httpClient := &http.Client{Timeout: 5 * time.Second}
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
		resp, err := httpClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != wantStatus {
			t.Fatalf("%s %s status=%d want=%d", method, path, resp.StatusCode, wantStatus)
		}
		var out map[string]any
		if wantStatus != http.StatusNoContent {
			_ = json.NewDecoder(resp.Body).Decode(&out)
		}
		return out
	}

	soon := time.Now().AddDate(0, 0, 5)
	created := doJSON(http.MethodPost, "/api/v1/clients", map[string]any{
		"nombre":    "Camila Rojas",
		"telefono":  "3105559988",
		"instagram": "@camilarojas",
		"direccion": "Cra 15 # 80-12",
		"alergias":  "Maní, almendras",
		"gustos":    "Chocolate semiamargo",
		"fechas_especiales": []map[string]any{
			{
				"etiqueta": "Cumpleaños Camila",
				"tipo":     "cumpleanos",
				"mes":      int(soon.Month()),
				"dia":      soon.Day(),
				"anio":     1994,
			},
		},
	}, http.StatusCreated)
	clientID := int64(created["id"].(float64))

	// Crear pedido vinculado a este cliente
	doJSON(http.MethodPost, "/api/v1/orders", map[string]any{
		"cliente_id":       clientID,
		"cliente_nombre":   "Camila Rojas",
		"cliente_telefono": "3105559988",
		"estado":           "confirmado",
		"fecha_entrega":    soon.Format("2006-01-02"),
		"items": []map[string]any{
			{
				"tipo":                "libre",
				"nombre":              "Torta chocolate 15 porciones",
				"cantidad":            1,
				"unidad":              "ud",
				"precio_unitario_cop": 110000,
				"subtotal_cop":        110000,
			},
		},
	}, http.StatusCreated)

	// Consultar detalle del cliente con historial
	detail := doJSON(http.MethodGet, fmt.Sprintf("/api/v1/clients/%d", clientID), nil, http.StatusOK)
	if detail["total_comprado_cop"].(float64) != 110000 {
		t.Fatalf("expected total_comprado_cop 110000, got %v", detail["total_comprado_cop"])
	}
	orders, ok := detail["pedidos"].([]any)
	if !ok || len(orders) != 1 {
		t.Fatalf("expected 1 order in client detail, got %v", detail["pedidos"])
	}

	// Consultar recordatorios próximos
	remResp := doJSON(http.MethodGet, "/api/v1/clients/reminders?days=30", nil, http.StatusOK)
	reminders, ok := remResp["data"].([]any)
	if !ok || len(reminders) != 1 {
		t.Fatalf("expected 1 upcoming reminder, got %v", remResp["data"])
	}
}
