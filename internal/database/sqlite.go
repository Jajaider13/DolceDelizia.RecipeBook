package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const CurrentSchemaVersion = 6

const schemaSQL = `
CREATE TABLE IF NOT EXISTS ingredientes (
	id                      INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre                  TEXT NOT NULL UNIQUE,
	unidad_base             TEXT NOT NULL DEFAULT 'g'
	                        CHECK (unidad_base IN ('g', 'ml', 'ud')),
	tipo                    TEXT NOT NULL DEFAULT 'materia_prima'
	                        CHECK (tipo IN ('materia_prima', 'empaque')),
	precio_compra           REAL NOT NULL DEFAULT 0,
	cantidad_compra         REAL NOT NULL DEFAULT 0,
	unidad_compra           TEXT NOT NULL DEFAULT '',
	merma_pct               REAL NOT NULL DEFAULT 0,
	costo_unitario_estimado REAL NOT NULL DEFAULT 0,
	proveedor               TEXT NOT NULL DEFAULT '',
	precio_updated_at       TEXT,
	created_at              TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS ingrediente_precios (
	id                    INTEGER PRIMARY KEY AUTOINCREMENT,
	ingrediente_id        INTEGER NOT NULL REFERENCES ingredientes(id) ON DELETE CASCADE,
	precio_compra         REAL NOT NULL DEFAULT 0,
	cantidad_compra       REAL NOT NULL DEFAULT 0,
	unidad_compra         TEXT NOT NULL DEFAULT '',
	merma_pct             REAL NOT NULL DEFAULT 0,
	costo_por_unidad_base REAL NOT NULL DEFAULT 0,
	es_estimado           INTEGER NOT NULL DEFAULT 0 CHECK (es_estimado IN (0, 1)),
	proveedor             TEXT NOT NULL DEFAULT '',
	notas                 TEXT NOT NULL DEFAULT '',
	registrado_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_ingrediente_precios_ing ON ingrediente_precios (ingrediente_id, registrado_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS recetas (
	id                             INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre                         TEXT NOT NULL UNIQUE,
	descripcion                    TEXT NOT NULL DEFAULT '',
	clasificacion                  TEXT NOT NULL DEFAULT 'general',
	rendimiento_base               REAL NOT NULL CHECK (rendimiento_base > 0),
	unidad_rendimiento             TEXT NOT NULL DEFAULT 'g'
	                               CHECK (unidad_rendimiento IN ('g', 'ml', 'ud', 'porciones')),
	imagen_path                    TEXT NOT NULL DEFAULT '',
	es_favorita                    INTEGER NOT NULL DEFAULT 0 CHECK (es_favorita IN (0, 1)),
	tiempo_activo_min              REAL NOT NULL DEFAULT 0,
	tiempo_horno_min               REAL NOT NULL DEFAULT 0,
	sobreescribir_tiempo_subrecetas INTEGER NOT NULL DEFAULT 0 CHECK (sobreescribir_tiempo_subrecetas IN (0, 1)),
	costo_estimado_rapido          REAL,
	precio_venta_fijado            REAL,
	margen_ganancia_pct            REAL,
	crecimiento_pct                REAL,
	comision_pct                   REAL,
	merma_cocina_pct               REAL,
	servicios_pct                  REAL,
	molde_diametro_cm              REAL,
	molde_alto_cm                  REAL,
	created_at                     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	updated_at                     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_recetas_clasificacion ON recetas (clasificacion);

CREATE TABLE IF NOT EXISTS receta_costos_extra (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	receta_id    INTEGER NOT NULL REFERENCES recetas(id) ON DELETE CASCADE,
	nombre       TEXT NOT NULL,
	categoria    TEXT NOT NULL DEFAULT 'otro'
	             CHECK (categoria IN ('empaque', 'decoracion', 'domicilio', 'otro')),
	monto        REAL NOT NULL CHECK (monto >= 0),
	es_escalable INTEGER NOT NULL DEFAULT 0 CHECK (es_escalable IN (0, 1)),
	es_estimado  INTEGER NOT NULL DEFAULT 0 CHECK (es_estimado IN (0, 1)),
	notas        TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_receta_costos_extra_receta ON receta_costos_extra (receta_id);

CREATE TABLE IF NOT EXISTS receta_ingredientes (
	receta_id      INTEGER NOT NULL REFERENCES recetas(id) ON DELETE CASCADE,
	ingrediente_id INTEGER NOT NULL REFERENCES ingredientes(id) ON DELETE RESTRICT,
	cantidad       REAL NOT NULL CHECK (cantidad > 0),
	unidad         TEXT NOT NULL,
	notas          TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (receta_id, ingrediente_id)
);

CREATE INDEX IF NOT EXISTS idx_receta_ingredientes_ingrediente_id ON receta_ingredientes (ingrediente_id);

CREATE TABLE IF NOT EXISTS receta_subrecetas (
	receta_id    INTEGER NOT NULL REFERENCES recetas(id) ON DELETE CASCADE,
	subreceta_id INTEGER NOT NULL REFERENCES recetas(id) ON DELETE RESTRICT,
	cantidad     REAL NOT NULL CHECK (cantidad > 0),
	notas        TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (receta_id, subreceta_id),
	CHECK (receta_id <> subreceta_id)
);

CREATE INDEX IF NOT EXISTS idx_receta_subrecetas_subreceta_id ON receta_subrecetas (subreceta_id);

CREATE TABLE IF NOT EXISTS receta_pasos (
	receta_id   INTEGER NOT NULL REFERENCES recetas(id) ON DELETE CASCADE,
	orden       INTEGER NOT NULL CHECK (orden > 0),
	instruccion TEXT NOT NULL,
	PRIMARY KEY (receta_id, orden)
);

CREATE TABLE IF NOT EXISTS ejecuciones (
	id                   INTEGER PRIMARY KEY AUTOINCREMENT,
	receta_id            INTEGER NOT NULL REFERENCES recetas(id) ON DELETE RESTRICT,
	estado               TEXT NOT NULL DEFAULT 'in_progress'
	                     CHECK (estado IN ('in_progress', 'completed', 'cancelled')),
	factor               REAL NOT NULL CHECK (factor > 0),
	rendimiento_esperado REAL NOT NULL CHECK (rendimiento_esperado > 0),
	unidad_rendimiento   TEXT NOT NULL,
	rendimiento_real     REAL CHECK (rendimiento_real > 0),
	varianza_pct         REAL,
	notas                TEXT NOT NULL DEFAULT '',
	snapshot             TEXT NOT NULL,
	costo_snapshot       TEXT NOT NULL DEFAULT '',
	started_at           TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	completed_at         TEXT
);

CREATE INDEX IF NOT EXISTS idx_ejecuciones_receta_id ON ejecuciones (receta_id);
CREATE INDEX IF NOT EXISTS idx_ejecuciones_estado ON ejecuciones (estado);

CREATE TABLE IF NOT EXISTS despensa_items (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	ingrediente_id INTEGER REFERENCES ingredientes(id) ON DELETE SET NULL,
	nombre         TEXT NOT NULL,
	categoria      TEXT NOT NULL DEFAULT 'otros'
	               CHECK (categoria IN ('lacteos', 'reposteria', 'frutas', 'galletas', 'otros')),
	cantidad       REAL NOT NULL DEFAULT 0 CHECK (cantidad >= 0),
	unidad         TEXT NOT NULL DEFAULT 'ud',
	punto_reorden  REAL NOT NULL DEFAULT 0 CHECK (punto_reorden >= 0),
	notas          TEXT NOT NULL DEFAULT '',
	created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	updated_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_despensa_categoria ON despensa_items (categoria);
CREATE INDEX IF NOT EXISTS idx_despensa_ingrediente_id ON despensa_items (ingrediente_id);

CREATE TABLE IF NOT EXISTS notas (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	titulo     TEXT NOT NULL,
	contenido  TEXT NOT NULL DEFAULT '',
	etiqueta   TEXT NOT NULL DEFAULT '',
	receta_id  INTEGER REFERENCES recetas(id) ON DELETE SET NULL,
	fijada     INTEGER NOT NULL DEFAULT 0 CHECK (fijada IN (0, 1)),
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_notas_fijada ON notas (fijada DESC, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_notas_receta_id ON notas (receta_id);

CREATE TABLE IF NOT EXISTS proximas_creaciones (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	titulo         TEXT NOT NULL,
	descripcion    TEXT NOT NULL DEFAULT '',
	fecha_objetivo TEXT NOT NULL DEFAULT '',
	estado         TEXT NOT NULL DEFAULT 'idea'
	               CHECK (estado IN ('idea', 'planificado', 'en_proceso', 'completado')),
	receta_id      INTEGER REFERENCES recetas(id) ON DELETE SET NULL,
	etiquetas      TEXT NOT NULL DEFAULT '[]',
	created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	updated_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_proximas_estado ON proximas_creaciones (estado);
CREATE INDEX IF NOT EXISTS idx_proximas_fecha ON proximas_creaciones (fecha_objetivo);

CREATE TABLE IF NOT EXISTS fotos (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	titulo      TEXT NOT NULL DEFAULT '',
	descripcion TEXT NOT NULL DEFAULT '',
	receta_id   INTEGER REFERENCES recetas(id) ON DELETE SET NULL,
	imagen_path TEXT NOT NULL,
	created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_fotos_receta_id ON fotos (receta_id);

CREATE TABLE IF NOT EXISTS app_kv (
	clave      TEXT PRIMARY KEY,
	valor      TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS tendencias_fuentes (
	id                INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre            TEXT NOT NULL,
	tipo              TEXT NOT NULL CHECK (tipo IN ('blog', 'youtube', 'pinterest')),
	url               TEXT NOT NULL UNIQUE,
	feed_url          TEXT NOT NULL DEFAULT '',
	categoria         TEXT NOT NULL DEFAULT '',
	idioma            TEXT NOT NULL DEFAULT '',
	activa            INTEGER NOT NULL DEFAULT 1 CHECK (activa IN (0, 1)),
	ultimo_sync_at    TEXT,
	ultimo_error      TEXT NOT NULL DEFAULT '',
	items_ultimo_sync INTEGER NOT NULL DEFAULT 0,
	created_at        TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS tendencias_items (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	fuente_id        INTEGER NOT NULL REFERENCES tendencias_fuentes(id) ON DELETE CASCADE,
	url_origen       TEXT NOT NULL UNIQUE,
	titulo           TEXT NOT NULL,
	descripcion      TEXT NOT NULL DEFAULT '',
	autor            TEXT NOT NULL DEFAULT '',
	tipo_contenido   TEXT NOT NULL DEFAULT 'articulo'
	                 CHECK (tipo_contenido IN ('articulo', 'video', 'pin')),
	categoria        TEXT NOT NULL DEFAULT 'otros',
	etiquetas        TEXT NOT NULL DEFAULT '[]',
	imagen_remota    TEXT NOT NULL DEFAULT '',
	imagen_path      TEXT NOT NULL DEFAULT '',
	video_id         TEXT NOT NULL DEFAULT '',
	ingredientes     TEXT NOT NULL DEFAULT '[]',
	pasos            TEXT NOT NULL DEFAULT '[]',
	tiempo_total_min INTEGER NOT NULL DEFAULT 0,
	porciones        TEXT NOT NULL DEFAULT '',
	tiene_receta     INTEGER NOT NULL DEFAULT 0 CHECK (tiene_receta IN (0, 1)),
	guardado         INTEGER NOT NULL DEFAULT 0 CHECK (guardado IN (0, 1)),
	descartado       INTEGER NOT NULL DEFAULT 0 CHECK (descartado IN (0, 1)),
	publicado_at     TEXT,
	fetched_at       TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_tendencias_items_fuente ON tendencias_items (fuente_id);
CREATE INDEX IF NOT EXISTS idx_tendencias_items_categoria ON tendencias_items (categoria);
CREATE INDEX IF NOT EXISTS idx_tendencias_items_publicado ON tendencias_items (publicado_at DESC);
CREATE INDEX IF NOT EXISTS idx_tendencias_items_guardado ON tendencias_items (guardado);

CREATE TABLE IF NOT EXISTS clientes (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre     TEXT NOT NULL,
	telefono   TEXT NOT NULL DEFAULT '',
	instagram  TEXT NOT NULL DEFAULT '',
	direccion  TEXT NOT NULL DEFAULT '',
	alergias   TEXT NOT NULL DEFAULT '',
	gustos     TEXT NOT NULL DEFAULT '',
	notas      TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_clientes_nombre ON clientes (nombre);

CREATE TABLE IF NOT EXISTS cliente_fechas (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	cliente_id INTEGER NOT NULL REFERENCES clientes(id) ON DELETE CASCADE,
	etiqueta   TEXT NOT NULL,
	tipo       TEXT NOT NULL DEFAULT 'cumpleanos'
	           CHECK (tipo IN ('cumpleanos', 'aniversario', 'otro')),
	mes        INTEGER NOT NULL CHECK (mes BETWEEN 1 AND 12),
	dia        INTEGER NOT NULL CHECK (dia BETWEEN 1 AND 31),
	anio       INTEGER,
	notas      TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_cliente_fechas_cliente ON cliente_fechas (cliente_id);
CREATE INDEX IF NOT EXISTS idx_cliente_fechas_mes_dia ON cliente_fechas (mes, dia);

CREATE TABLE IF NOT EXISTS pedidos (
	id                     INTEGER PRIMARY KEY AUTOINCREMENT,
	codigo                 TEXT NOT NULL UNIQUE,
	cliente_id             INTEGER REFERENCES clientes(id) ON DELETE SET NULL,
	cliente_nombre         TEXT NOT NULL,
	cliente_telefono       TEXT NOT NULL DEFAULT '',
	estado                 TEXT NOT NULL DEFAULT 'cotizado'
	                       CHECK (estado IN ('cotizado', 'confirmado', 'en_produccion', 'listo', 'entregado', 'cancelado')),
	fecha_entrega          TEXT NOT NULL DEFAULT '',
	hora_entrega           TEXT NOT NULL DEFAULT '',
	tipo_entrega           TEXT NOT NULL DEFAULT 'recoge'
	                       CHECK (tipo_entrega IN ('recoge', 'domicilio')),
	direccion_entrega      TEXT NOT NULL DEFAULT '',
	tematica               TEXT NOT NULL DEFAULT '',
	dedicatoria            TEXT NOT NULL DEFAULT '',
	imagen_referencia_path TEXT NOT NULL DEFAULT '',
	notas                  TEXT NOT NULL DEFAULT '',
	subtotal_cop           REAL NOT NULL DEFAULT 0,
	descuento_cop          REAL NOT NULL DEFAULT 0,
	total_cop              REAL NOT NULL DEFAULT 0,
	costo_estimado_cop     REAL NOT NULL DEFAULT 0,
	ganancia_estimada_cop  REAL NOT NULL DEFAULT 0,
	created_at             TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	updated_at             TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_pedidos_estado ON pedidos (estado);
CREATE INDEX IF NOT EXISTS idx_pedidos_fecha_entrega ON pedidos (fecha_entrega);
CREATE INDEX IF NOT EXISTS idx_pedidos_cliente ON pedidos (cliente_id);

CREATE TABLE IF NOT EXISTS pedido_items (
	id                  INTEGER PRIMARY KEY AUTOINCREMENT,
	pedido_id           INTEGER NOT NULL REFERENCES pedidos(id) ON DELETE CASCADE,
	tipo                TEXT NOT NULL DEFAULT 'receta'
	                    CHECK (tipo IN ('receta', 'libre')),
	receta_id           INTEGER REFERENCES recetas(id) ON DELETE SET NULL,
	nombre              TEXT NOT NULL,
	factor              REAL NOT NULL DEFAULT 1,
	cantidad            REAL NOT NULL DEFAULT 1,
	unidad              TEXT NOT NULL DEFAULT 'ud',
	costo_operativo_cop REAL NOT NULL DEFAULT 0,
	precio_unitario_cop REAL NOT NULL DEFAULT 0,
	subtotal_cop        REAL NOT NULL DEFAULT 0,
	ejecucion_id        INTEGER REFERENCES ejecuciones(id) ON DELETE SET NULL,
	notas               TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_pedido_items_pedido ON pedido_items (pedido_id);

CREATE TABLE IF NOT EXISTS pedido_pagos (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	pedido_id  INTEGER NOT NULL REFERENCES pedidos(id) ON DELETE CASCADE,
	monto_cop  REAL NOT NULL CHECK (monto_cop > 0),
	metodo     TEXT NOT NULL DEFAULT 'efectivo'
	           CHECK (metodo IN ('efectivo', 'nequi', 'daviplata', 'transferencia', 'otro')),
	referencia TEXT NOT NULL DEFAULT '',
	notas      TEXT NOT NULL DEFAULT '',
	pagado_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_pedido_pagos_pedido ON pedido_pagos (pedido_id, pagado_at DESC);

CREATE TABLE IF NOT EXISTS gastos (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	fecha      TEXT NOT NULL,
	concepto   TEXT NOT NULL,
	categoria  TEXT NOT NULL DEFAULT 'otros'
	           CHECK (categoria IN ('insumos', 'empaques', 'servicios', 'publicidad', 'equipos', 'otros')),
	monto_cop  REAL NOT NULL CHECK (monto_cop > 0),
	es_fijo    INTEGER NOT NULL DEFAULT 0 CHECK (es_fijo IN (0, 1)),
	notas      TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_gastos_fecha ON gastos (fecha DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_gastos_categoria ON gastos (categoria);
`

func OpenSQLite(ctx context.Context, dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("creando directorio de base de datos: %w", err)
	}

	preExistingFile := false
	if info, statErr := os.Stat(dbPath); statErr == nil && !info.IsDir() && info.Size() > 0 {
		preExistingFile = true
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("abriendo SQLite %s: %w", dbPath, err)
	}

	// Una sola conexión mantiene PRAGMA foreign_keys activo y evita SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("haciendo ping a SQLite: %w", err)
	}

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, p := range pragmas {
		if _, err := db.ExecContext(ctx, p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("aplicando %s: %w", p, err)
		}
	}

	if err := MigrateWithBackup(ctx, db, dbPath, preExistingFile); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ejecutando migraciones SQLite: %w", err)
	}

	return db, nil
}

// BackupDatabase crea una copia consistente e independiente de SQLite usando VACUUM INTO.
func BackupDatabase(ctx context.Context, db *sql.DB, destPath string) error {
	cleanPath := filepath.Clean(destPath)
	if cleanPath == "" || strings.ContainsAny(cleanPath, "\x00\n\r") {
		return fmt.Errorf("ruta de respaldo inválida: %q", destPath)
	}
	if err := os.MkdirAll(filepath.Dir(cleanPath), 0o755); err != nil {
		return fmt.Errorf("creando directorio de respaldo: %w", err)
	}
	_ = os.Remove(cleanPath)

	escaped := strings.ReplaceAll(cleanPath, "'", "''")
	if _, err := db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return fmt.Errorf("ejecutando VACUUM INTO %s: %w", cleanPath, err)
	}
	return nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	return MigrateWithBackup(ctx, db, "", false)
}

type schemaMigration struct {
	version int
	name    string
	up      func(ctx context.Context, db *sql.DB) error
}

func MigrateWithBackup(ctx context.Context, db *sql.DB, dbPath string, preExistingFile bool) error {
	currentVer, err := getUserVersion(ctx, db)
	if err != nil {
		return err
	}

	// Si es una BD existente con tablas de usuario en una versión anterior, respaldar antes de migrar.
	if preExistingFile && dbPath != "" && currentVer < CurrentSchemaVersion {
		var userTables int
		if err := db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`,
		).Scan(&userTables); err == nil && userTables > 0 {
			backupName := fmt.Sprintf("dolcedelizia-pre-v%d-%s.db", CurrentSchemaVersion, time.Now().UTC().Format("20060102-150405"))
			backupPath := filepath.Join(filepath.Dir(dbPath), "backups", backupName)
			if err := BackupDatabase(ctx, db, backupPath); err != nil {
				return fmt.Errorf("creando respaldo previo a migración: %w", err)
			}
		}
	}

	migrations := []schemaMigration{
		{
			version: 1,
			name:    "base_schema",
			up: func(ctx context.Context, db *sql.DB) error {
				if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
					return err
				}
				return ensureColumns(ctx, db, []additiveColumn{
					{"recetas", "imagen_path", `ALTER TABLE recetas ADD COLUMN imagen_path TEXT NOT NULL DEFAULT ''`},
					{"recetas", "es_favorita", `ALTER TABLE recetas ADD COLUMN es_favorita INTEGER NOT NULL DEFAULT 0`},
				})
			},
		},
		{
			version: 2,
			name:    "costing_and_snapshots",
			up: func(ctx context.Context, db *sql.DB) error {
				if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
					return err
				}
				return ensureColumns(ctx, db, []additiveColumn{
					{"recetas", "tiempo_activo_min", `ALTER TABLE recetas ADD COLUMN tiempo_activo_min REAL NOT NULL DEFAULT 0`},
					{"recetas", "tiempo_horno_min", `ALTER TABLE recetas ADD COLUMN tiempo_horno_min REAL NOT NULL DEFAULT 0`},
					{"recetas", "sobreescribir_tiempo_subrecetas", `ALTER TABLE recetas ADD COLUMN sobreescribir_tiempo_subrecetas INTEGER NOT NULL DEFAULT 0`},
					{"recetas", "costo_estimado_rapido", `ALTER TABLE recetas ADD COLUMN costo_estimado_rapido REAL`},
					{"recetas", "precio_venta_fijado", `ALTER TABLE recetas ADD COLUMN precio_venta_fijado REAL`},
					{"recetas", "margen_ganancia_pct", `ALTER TABLE recetas ADD COLUMN margen_ganancia_pct REAL`},
					{"recetas", "crecimiento_pct", `ALTER TABLE recetas ADD COLUMN crecimiento_pct REAL`},
					{"recetas", "comision_pct", `ALTER TABLE recetas ADD COLUMN comision_pct REAL`},
					{"recetas", "merma_cocina_pct", `ALTER TABLE recetas ADD COLUMN merma_cocina_pct REAL`},
					{"recetas", "servicios_pct", `ALTER TABLE recetas ADD COLUMN servicios_pct REAL`},
					{"ingredientes", "tipo", `ALTER TABLE ingredientes ADD COLUMN tipo TEXT NOT NULL DEFAULT 'materia_prima'`},
					{"ingredientes", "precio_compra", `ALTER TABLE ingredientes ADD COLUMN precio_compra REAL NOT NULL DEFAULT 0`},
					{"ingredientes", "cantidad_compra", `ALTER TABLE ingredientes ADD COLUMN cantidad_compra REAL NOT NULL DEFAULT 0`},
					{"ingredientes", "unidad_compra", `ALTER TABLE ingredientes ADD COLUMN unidad_compra TEXT NOT NULL DEFAULT ''`},
					{"ingredientes", "merma_pct", `ALTER TABLE ingredientes ADD COLUMN merma_pct REAL NOT NULL DEFAULT 0`},
					{"ingredientes", "costo_unitario_estimado", `ALTER TABLE ingredientes ADD COLUMN costo_unitario_estimado REAL NOT NULL DEFAULT 0`},
					{"ingredientes", "proveedor", `ALTER TABLE ingredientes ADD COLUMN proveedor TEXT NOT NULL DEFAULT ''`},
					{"ingredientes", "precio_updated_at", `ALTER TABLE ingredientes ADD COLUMN precio_updated_at TEXT`},
					{"ejecuciones", "costo_snapshot", `ALTER TABLE ejecuciones ADD COLUMN costo_snapshot TEXT NOT NULL DEFAULT ''`},
				})
			},
		},
		{
			version: 3,
			name:    "orders_and_payments",
			up: func(ctx context.Context, db *sql.DB) error {
				_, err := db.ExecContext(ctx, schemaSQL)
				return err
			},
		},
		{
			version: 4,
			name:    "recipe_pan_dimensions",
			up: func(ctx context.Context, db *sql.DB) error {
				return ensureColumns(ctx, db, []additiveColumn{
					{"recetas", "molde_diametro_cm", `ALTER TABLE recetas ADD COLUMN molde_diametro_cm REAL`},
					{"recetas", "molde_alto_cm", `ALTER TABLE recetas ADD COLUMN molde_alto_cm REAL`},
				})
			},
		},
		{
			version: 5,
			name:    "finance_expenses",
			up: func(ctx context.Context, db *sql.DB) error {
				_, err := db.ExecContext(ctx, schemaSQL)
				return err
			},
		},
		{
			version: 6,
			name:    "clients_crm",
			up: func(ctx context.Context, db *sql.DB) error {
				if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
					return err
				}
				if err := ensureColumns(ctx, db, []additiveColumn{
					{"pedidos", "cliente_id", `ALTER TABLE pedidos ADD COLUMN cliente_id INTEGER REFERENCES clientes(id) ON DELETE SET NULL`},
				}); err != nil {
					return err
				}
				_, err := db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_pedidos_cliente ON pedidos (cliente_id)`)
				return err
			},
		},
	}

	for _, m := range migrations {
		if currentVer >= m.version {
			continue
		}
		if err := m.up(ctx, db); err != nil {
			return fmt.Errorf("migración v%d (%s): %w", m.version, m.name, err)
		}
		if err := setUserVersion(ctx, db, m.version); err != nil {
			return fmt.Errorf("actualizando user_version a %d: %w", m.version, err)
		}
		currentVer = m.version
	}

	return nil
}

type additiveColumn struct {
	table  string
	column string
	ddl    string
}

func ensureColumns(ctx context.Context, db *sql.DB, cols []additiveColumn) error {
	for _, col := range cols {
		exists, err := hasColumn(ctx, db, col.table, col.column)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := db.ExecContext(ctx, col.ddl); err != nil {
				return err
			}
		}
	}
	return nil
}

func getUserVersion(ctx context.Context, db *sql.DB) (int, error) {
	var v int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return 0, fmt.Errorf("leyendo PRAGMA user_version: %w", err)
	}
	return v, nil
}

func setUserVersion(ctx context.Context, db *sql.DB, v int) error {
	if _, err := db.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", v)); err != nil {
		return err
	}
	return nil
}

func hasColumn(ctx context.Context, db *sql.DB, table, column string) (bool, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

func ParseTime(s string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("formato de fecha inválido: %q", s)
}
