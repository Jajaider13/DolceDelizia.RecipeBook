package backup_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"DolceDelizia.RecipeBook/internal/backup"
	"DolceDelizia.RecipeBook/internal/database"
)

func TestExportAndRestoreZipRoundTrip(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images")
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		t.Fatalf("mkdir images: %v", err)
	}

	db, err := database.OpenSQLite(ctx, filepath.Join(dataDir, "dolcedelizia.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()

	// Sembrar datos + una imagen real.
	if _, err := db.ExecContext(ctx, `INSERT INTO ingredientes (nombre, unidad_base, precio_compra, cantidad_compra, unidad_compra) VALUES ('Harina', 'g', 10000, 1000, 'g')`); err != nil {
		t.Fatalf("seed ingredient: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO recetas (nombre, clasificacion, rendimiento_base, unidad_rendimiento) VALUES ('Torta Vainilla', 'pasteleria', 12, 'porciones')`); err != nil {
		t.Fatalf("seed recipe: %v", err)
	}
	imgBytes := []byte("fake-png-content-12345")
	if err := os.WriteFile(filepath.Join(imagesDir, "foto.png"), imgBytes, 0o644); err != nil {
		t.Fatalf("write image: %v", err)
	}

	svc := backup.NewService(db, dataDir, imagesDir)

	zipBytes, filename, err := svc.ExportZip(ctx)
	if err != nil {
		t.Fatalf("ExportZip: %v", err)
	}
	if filename == "" || filepath.Ext(filename) != ".zip" {
		t.Fatalf("unexpected filename: %q", filename)
	}

	// Verificar contenido del zip.
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	found := map[string]bool{}
	for _, f := range zr.File {
		found[f.Name] = true
	}
	for _, want := range []string{"manifest.json", "dolcedelizia.db", "images/foto.png"} {
		if !found[want] {
			t.Fatalf("expected %s in backup zip, found=%v", want, found)
		}
	}

	// Mutar estado actual (borrar receta, ingrediente e imagen).
	if _, err := db.ExecContext(ctx, `DELETE FROM recetas`); err != nil {
		t.Fatalf("delete recipes: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM ingredientes`); err != nil {
		t.Fatalf("delete ingredients: %v", err)
	}
	_ = os.Remove(filepath.Join(imagesDir, "foto.png"))

	// Restaurar desde el zip.
	summary, err := svc.RestoreZip(ctx, zipBytes)
	if err != nil {
		t.Fatalf("RestoreZip: %v", err)
	}
	if summary.ImagesRestored != 1 || summary.TablesRestored == 0 {
		t.Fatalf("unexpected restore summary: %+v", summary)
	}
	if _, err := os.Stat(summary.PreRestoreBackupPath); err != nil {
		t.Fatalf("expected pre-restore safety backup at %s: %v", summary.PreRestoreBackupPath, err)
	}

	// Verificar que los datos y la imagen volvieron intactos.
	var recCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM recetas WHERE nombre = 'Torta Vainilla'`).Scan(&recCount); err != nil {
		t.Fatalf("query restored recipe: %v", err)
	}
	if recCount != 1 {
		t.Fatalf("expected 1 restored recipe, got %d", recCount)
	}

	restoredImg, err := os.ReadFile(filepath.Join(imagesDir, "foto.png"))
	if err != nil {
		t.Fatalf("read restored image: %v", err)
	}
	if !bytes.Equal(restoredImg, imgBytes) {
		t.Fatalf("restored image mismatch")
	}
}

func TestRestoreRejectsMalformedAndZipSlip(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images")
	_ = os.MkdirAll(imagesDir, 0o755)

	db, err := database.OpenSQLite(ctx, filepath.Join(dataDir, "dolcedelizia.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()

	svc := backup.NewService(db, dataDir, imagesDir)

	makeZip := func(files map[string][]byte) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, content := range files {
			w, _ := zw.Create(name)
			_, _ = w.Write(content)
		}
		_ = zw.Close()
		return buf.Bytes()
	}

	// 1. Zip sin dolcedelizia.db
	if _, err := svc.RestoreZip(ctx, makeZip(map[string][]byte{"manifest.json": []byte("{}")})); !errors.Is(err, backup.ErrInvalidBackup) {
		t.Fatalf("expected ErrInvalidBackup for missing db, got %v", err)
	}

	// 2. Zip con dolcedelizia.db corrupto (no SQLite)
	if _, err := svc.RestoreZip(ctx, makeZip(map[string][]byte{"dolcedelizia.db": []byte("not a sqlite file")})); !errors.Is(err, backup.ErrInvalidBackup) {
		t.Fatalf("expected ErrInvalidBackup for corrupt db, got %v", err)
	}

	// 3. Zip Slip traversal
	if _, err := svc.RestoreZip(ctx, makeZip(map[string][]byte{
		"dolcedelizia.db":     []byte("SQLite format 3\x00"),
		"images/../../evil.txt": []byte("evil"),
	})); !errors.Is(err, backup.ErrInvalidBackup) {
		t.Fatalf("expected ErrInvalidBackup for zip slip, got %v", err)
	}
}
