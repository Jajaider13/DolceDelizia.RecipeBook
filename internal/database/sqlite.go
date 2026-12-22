package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS ingredientes (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre      TEXT NOT NULL UNIQUE,
	unidad_base TEXT NOT NULL DEFAULT 'g'
	            CHECK (unidad_base IN ('g', 'ml', 'ud')),
	created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS recetas (
	id                 INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre             TEXT NOT NULL UNIQUE,
	descripcion        TEXT NOT NULL DEFAULT '',
	clasificacion      TEXT NOT NULL DEFAULT 'general',
	rendimiento_base   REAL NOT NULL CHECK (rendimiento_base > 0),
	unidad_rendimiento TEXT NOT NULL DEFAULT 'g'
	                   CHECK (unidad_rendimiento IN ('g', 'ml', 'ud', 'porciones')),
	imagen_path        TEXT NOT NULL DEFAULT '',
	es_favorita        INTEGER NOT NULL DEFAULT 0 CHECK (es_favorita IN (0, 1)),
	created_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
	updated_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_recetas_clasificacion ON recetas (clasificacion);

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
`

func OpenSQLite(ctx context.Context, dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("creando directorio de base de datos: %w", err)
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

	if err := Migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ejecutando migraciones SQLite: %w", err)
	}

	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return err
	}

	// Migración aditiva para bases de datos creadas antes de imagen_path.
	hasImagePath, err := hasColumn(ctx, db, "recetas", "imagen_path")
	if err != nil {
		return err
	}
	if !hasImagePath {
		if _, err := db.ExecContext(ctx, `ALTER TABLE recetas ADD COLUMN imagen_path TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}

	// Migración aditiva para bases de datos creadas antes de es_favorita.
	hasFavorita, err := hasColumn(ctx, db, "recetas", "es_favorita")
	if err != nil {
		return err
	}
	if !hasFavorita {
		if _, err := db.ExecContext(ctx, `ALTER TABLE recetas ADD COLUMN es_favorita INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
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
