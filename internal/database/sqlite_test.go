package database_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"DolceDelizia.RecipeBook/internal/database"
	_ "modernc.org/sqlite"
)

func TestMigrateFromLegacyV0CreatesBackupAndPreservesData(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "dolcedelizia.db")

	// Crear una BD legacy v0 (esquema inicial sin imagen_path, es_favorita ni columnas de costos, user_version=0).
	legacyDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	legacySchema := `
	CREATE TABLE ingredientes (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre      TEXT NOT NULL UNIQUE,
		unidad_base TEXT NOT NULL DEFAULT 'g',
		created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
	);
	CREATE TABLE recetas (
		id                 INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre             TEXT NOT NULL UNIQUE,
		descripcion        TEXT NOT NULL DEFAULT '',
		clasificacion      TEXT NOT NULL DEFAULT 'general',
		rendimiento_base   REAL NOT NULL,
		unidad_rendimiento TEXT NOT NULL DEFAULT 'g',
		created_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
		updated_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
	);
	CREATE TABLE ejecuciones (
		id                   INTEGER PRIMARY KEY AUTOINCREMENT,
		receta_id            INTEGER NOT NULL,
		estado               TEXT NOT NULL DEFAULT 'in_progress',
		factor               REAL NOT NULL,
		rendimiento_esperado REAL NOT NULL,
		unidad_rendimiento   TEXT NOT NULL,
		rendimiento_real     REAL,
		varianza_pct         REAL,
		notas                TEXT NOT NULL DEFAULT '',
		snapshot             TEXT NOT NULL,
		started_at           TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
		completed_at         TEXT
	);
	INSERT INTO ingredientes (nombre, unidad_base) VALUES ('Azúcar', 'g');
	INSERT INTO recetas (nombre, clasificacion, rendimiento_base, unidad_rendimiento)
	VALUES ('Bizcocho Legacy', 'pasteleria', 10, 'porciones');
	`
	if _, err := legacyDB.ExecContext(ctx, legacySchema); err != nil {
		_ = legacyDB.Close()
		t.Fatalf("seed legacy schema: %v", err)
	}
	if err := legacyDB.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}

	// Abrir con OpenSQLite debe respaldar la v0 y migrar a CurrentSchemaVersion.
	db, err := database.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite on legacy db: %v", err)
	}
	defer db.Close()

	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("query user_version: %v", err)
	}
	if version != database.CurrentSchemaVersion {
		t.Fatalf("expected user_version=%d, got %d", database.CurrentSchemaVersion, version)
	}

	// Verificar que se creó el backup automático pre-migración.
	matches, err := filepath.Glob(filepath.Join(dir, "backups", "dolcedelizia-pre-v*.db"))
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 pre-migration backup, got %d (%v)", len(matches), matches)
	}

	// Verificar que los datos legacy sobrevivieron y existen las nuevas columnas/tablas.
	var ingName string
	var precioCompra float64
	if err := db.QueryRowContext(ctx, `SELECT nombre, precio_compra FROM ingredientes WHERE nombre = 'Azúcar'`).Scan(&ingName, &precioCompra); err != nil {
		t.Fatalf("query migrated ingredient: %v", err)
	}

	var recName string
	var fav int
	var moldeDiam, moldeAlto sql.NullFloat64
	if err := db.QueryRowContext(ctx, `SELECT nombre, es_favorita, molde_diametro_cm, molde_alto_cm FROM recetas WHERE nombre = 'Bizcocho Legacy'`).Scan(&recName, &fav, &moldeDiam, &moldeAlto); err != nil {
		t.Fatalf("query migrated recipe: %v", err)
	}

	var extraTableCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('ingrediente_precios', 'receta_costos_extra', 'pedidos', 'pedido_items', 'pedido_pagos', 'gastos', 'clientes', 'cliente_fechas')`).Scan(&extraTableCount); err != nil {
		t.Fatalf("query new tables: %v", err)
	}
	if extraTableCount != 8 {
		t.Fatalf("expected 8 new tables, got %d", extraTableCount)
	}

	// Verificar que pedidos tiene la columna cliente_id tras migrar a v6.
	var clienteID sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT cliente_id FROM pedidos LIMIT 1`).Scan(&clienteID); err != nil && err != sql.ErrNoRows {
		t.Fatalf("expected pedidos.cliente_id column to exist, got err: %v", err)
	}
}

func TestOpenSQLiteIdempotentNoExtraBackup(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "dolcedelizia.db")

	db1, err := database.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("first OpenSQLite: %v", err)
	}
	_ = db1.Close()

	db2, err := database.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("second OpenSQLite: %v", err)
	}
	defer db2.Close()

	matches, _ := filepath.Glob(filepath.Join(dir, "backups", "*.db"))
	if len(matches) != 0 {
		t.Fatalf("expected 0 backups for fresh up-to-date db, got %d", len(matches))
	}
}

func TestBackupDatabaseUsesVacuumInto(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "dolcedelizia.db")

	db, err := database.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, `INSERT INTO ingredientes (nombre, unidad_base) VALUES ('Cacao', 'g')`); err != nil {
		t.Fatalf("insert ingredient: %v", err)
	}

	dest := filepath.Join(dir, "snapshots", "copy.db")
	if err := database.BackupDatabase(ctx, db, dest); err != nil {
		t.Fatalf("BackupDatabase: %v", err)
	}

	copyDB, err := sql.Open("sqlite", dest)
	if err != nil {
		t.Fatalf("open backup copy: %v", err)
	}
	defer copyDB.Close()

	var count int
	if err := copyDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM ingredientes WHERE nombre = 'Cacao'`).Scan(&count); err != nil {
		t.Fatalf("query backup copy: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 Cacao row in backup copy, got %d", count)
	}
}
