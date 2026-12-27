package localapp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"DolceDelizia.RecipeBook/pkg/localapp"
)

func TestOpenAPIContractAndSystemBackupHTTP(t *testing.T) {
	// 1. Verificar que docs/openapi.yaml declara los endpoints críticos.
	specBytes, err := os.ReadFile(filepath.Join("..", "..", "docs", "openapi.yaml"))
	if err != nil {
		t.Fatalf("leyendo docs/openapi.yaml: %v", err)
	}
	spec := string(specBytes)
	requiredPaths := []string{
		"/health:",
		"/api/v1/ingredients:",
		"/api/v1/ingredients/{id}/price-history:",
		"/api/v1/recipes:",
		"/api/v1/recipes/{id}/scale:",
		"/api/v1/costs/config:",
		"/api/v1/costs/overview:",
		"/api/v1/costs/recipes/{id}/calculate:",
		"/api/v1/costs/modular/calculate:",
		"/api/v1/executions:",
		"/api/v1/system/backup:",
		"/api/v1/system/restore:",
		"/api/v1/system/update/check:",
		"/api/v1/system/update/apply:",
		"/api/v1/orders:",
		"/api/v1/orders/{id}/payments:",
		"/api/v1/orders/{id}/items/{itemId}/start-production:",
		"/api/v1/shopping/generate:",
		"/api/v1/shopping/purchase:",
		"/api/v1/finance/summary:",
		"/api/v1/finance/expenses:",
		"/api/v1/clients:",
		"/api/v1/clients/{id}:",
		"/api/v1/clients/reminders:",
	}
	for _, p := range requiredPaths {
		if !strings.Contains(spec, p) {
			t.Fatalf("docs/openapi.yaml no declara la ruta requerida %s", p)
		}
	}

	// 2. Arrancar servidor embebido y verificar contratos de respuesta clave + backup/restore HTTP.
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

	// Contrato GET /api/v1/costs/config
	resp, err := client.Get(srv.BaseURL() + "/api/v1/costs/config")
	if err != nil {
		t.Fatalf("GET /costs/config: %v", err)
	}
	var cfg map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&cfg)
	resp.Body.Close()
	for _, key := range []string{"configurado", "moneda", "modo_servicios", "tarifa_hora_trabajo", "margen_ganancia_pct", "redondeo_cop"} {
		if _, ok := cfg[key]; !ok {
			t.Fatalf("contrato /costs/config falta clave %q", key)
		}
	}

	// Contrato GET /api/v1/costs/overview
	resp, err = client.Get(srv.BaseURL() + "/api/v1/costs/overview")
	if err != nil {
		t.Fatalf("GET /costs/overview: %v", err)
	}
	var ov map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&ov)
	resp.Body.Close()
	for _, key := range []string{"configurado", "config", "resumen", "recetas"} {
		if _, ok := ov[key]; !ok {
			t.Fatalf("contrato /costs/overview falta clave %q", key)
		}
	}

	// Contrato GET /api/v1/system/backup + POST /api/v1/system/restore
	resp, err = client.Get(srv.BaseURL() + "/api/v1/system/backup")
	if err != nil {
		t.Fatalf("GET /system/backup: %v", err)
	}
	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Content-Type"), "application/zip") {
		resp.Body.Close()
		t.Fatalf("GET /system/backup status=%d ct=%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	zipBytes, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || len(zipBytes) == 0 {
		t.Fatalf("reading backup zip: err=%v len=%d", err, len(zipBytes))
	}

	var formBuf bytes.Buffer
	mw := multipart.NewWriter(&formBuf)
	part, err := mw.CreateFormFile("backup", "test-backup.zip")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = part.Write(zipBytes)
	_ = mw.Close()

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.BaseURL()+"/api/v1/system/restore", &formBuf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	restoreResp, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST /system/restore: %v", err)
	}
	defer restoreResp.Body.Close()
	if restoreResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /system/restore status=%d want=200", restoreResp.StatusCode)
	}
	var summary map[string]any
	_ = json.NewDecoder(restoreResp.Body).Decode(&summary)
	for _, key := range []string{"tables_restored", "images_restored", "pre_restore_backup_path"} {
		if _, ok := summary[key]; !ok {
			t.Fatalf("contrato /system/restore falta clave %q", key)
		}
	}
}
