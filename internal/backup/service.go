package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"DolceDelizia.RecipeBook/internal/database"
)

const (
	maxBackupBytes     int64 = 200 << 20 // 200 MB
	maxSingleFileBytes int64 = 100 << 20 // 100 MB
	sqliteHeader             = "SQLite format 3\x00"
)

type Manifest struct {
	App           string `json:"app"`
	SchemaVersion int    `json:"schema_version"`
	CreatedAt     string `json:"created_at"`
	ImagesCount   int    `json:"images_count"`
}

type RestoreSummary struct {
	TablesRestored       int    `json:"tables_restored"`
	ImagesRestored       int    `json:"images_restored"`
	PreRestoreBackupPath string `json:"pre_restore_backup_path"`
}

type Service struct {
	mu        sync.Mutex
	db        *sql.DB
	dataDir   string
	imagesDir string
}

func NewService(db *sql.DB, dataDir, imagesDir string) *Service {
	return &Service{
		db:        db,
		dataDir:   dataDir,
		imagesDir: imagesDir,
	}
}

func (s *Service) ExportZip(ctx context.Context) ([]byte, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tmpDir, err := os.MkdirTemp("", "dolcedelizia-export-*")
	if err != nil {
		return nil, "", fmt.Errorf("creando directorio temporal de respaldo: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	dbSnapshotPath := filepath.Join(tmpDir, "dolcedelizia.db")
	if err := database.BackupDatabase(ctx, s.db, dbSnapshotPath); err != nil {
		return nil, "", fmt.Errorf("generando snapshot SQLite: %w", err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	dbBytes, err := os.ReadFile(dbSnapshotPath)
	if err != nil {
		_ = zw.Close()
		return nil, "", fmt.Errorf("leyendo snapshot SQLite: %w", err)
	}
	if err := writeZipEntry(zw, "dolcedelizia.db", dbBytes); err != nil {
		_ = zw.Close()
		return nil, "", err
	}

	imagesCount := 0
	if s.imagesDir != "" {
		entries, readErr := os.ReadDir(s.imagesDir)
		if readErr == nil {
			for _, e := range entries {
				if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
					continue
				}
				name := filepath.Base(e.Name())
				if name == "" || strings.Contains(name, "..") {
					continue
				}
				data, err := os.ReadFile(filepath.Join(s.imagesDir, name))
				if err != nil {
					continue
				}
				if err := writeZipEntry(zw, "images/"+name, data); err != nil {
					_ = zw.Close()
					return nil, "", err
				}
				imagesCount++
			}
		}
	}

	manifest := Manifest{
		App:           "DolceDelizia",
		SchemaVersion: database.CurrentSchemaVersion,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
		ImagesCount:   imagesCount,
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		_ = zw.Close()
		return nil, "", err
	}
	if err := writeZipEntry(zw, "manifest.json", manifestBytes); err != nil {
		_ = zw.Close()
		return nil, "", err
	}

	if err := zw.Close(); err != nil {
		return nil, "", fmt.Errorf("cerrando archivo zip: %w", err)
	}

	filename := fmt.Sprintf("dolcedelizia-backup-%s.zip", time.Now().Format("20060102-1504"))
	return buf.Bytes(), filename, nil
}

func (s *Service) RestoreZip(ctx context.Context, zipBytes []byte) (*RestoreSummary, error) {
	if int64(len(zipBytes)) == 0 || int64(len(zipBytes)) > maxBackupBytes {
		return nil, fmt.Errorf("%w: tamaño de respaldo inválido", ErrInvalidBackup)
	}

	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return nil, fmt.Errorf("%w: no es un archivo ZIP válido", ErrInvalidBackup)
	}

	tmpDir, err := os.MkdirTemp("", "dolcedelizia-restore-*")
	if err != nil {
		return nil, fmt.Errorf("creando directorio temporal de restauración: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	tmpImagesDir := filepath.Join(tmpDir, "images")
	if err := os.MkdirAll(tmpImagesDir, 0o755); err != nil {
		return nil, err
	}

	var tmpDBPath string
	extractedImages := make([]string, 0)

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if err := validateZipPath(f.Name); err != nil {
			return nil, err
		}
		data, err := readZipFileLimited(f, maxSingleFileBytes)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidBackup, err)
		}

		switch {
		case f.Name == "dolcedelizia.db":
			if len(data) < len(sqliteHeader) || string(data[:len(sqliteHeader)]) != sqliteHeader {
				return nil, fmt.Errorf("%w: dolcedelizia.db no tiene cabecera SQLite válida", ErrInvalidBackup)
			}
			tmpDBPath = filepath.Join(tmpDir, "dolcedelizia.db")
			if err := os.WriteFile(tmpDBPath, data, 0o600); err != nil {
				return nil, err
			}
		case f.Name == "manifest.json":
			// Opcional, ya validado el nombre.
		case strings.HasPrefix(f.Name, "images/"):
			base := path.Base(f.Name)
			if err := os.WriteFile(filepath.Join(tmpImagesDir, base), data, 0o644); err != nil {
				return nil, err
			}
			extractedImages = append(extractedImages, base)
		default:
			return nil, fmt.Errorf("%w: archivo inesperado en respaldo: %s", ErrInvalidBackup, f.Name)
		}
	}

	if tmpDBPath == "" {
		return nil, fmt.Errorf("%w: el respaldo no contiene dolcedelizia.db", ErrInvalidBackup)
	}

	// Validar integridad y migrar la BD temporal al esquema actual si proviene de una versión anterior.
	srcDB, err := database.OpenSQLite(ctx, tmpDBPath)
	if err != nil {
		return nil, fmt.Errorf("%w: no se pudo abrir/migrar la BD del respaldo: %v", ErrInvalidBackup, err)
	}
	var integrity string
	if err := srcDB.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil || strings.ToLower(integrity) != "ok" {
		_ = srcDB.Close()
		return nil, fmt.Errorf("%w: la BD del respaldo falló integrity_check (%s)", ErrInvalidBackup, integrity)
	}
	_, _ = srcDB.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE);")
	if err := srcDB.Close(); err != nil {
		return nil, fmt.Errorf("cerrando BD temporal de respaldo: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Respaldo de seguridad automático antes de sobreescribir los datos actuales.
	preRestoreName := fmt.Sprintf("dolcedelizia-pre-restore-%s.db", time.Now().UTC().Format("20060102-150405"))
	preRestorePath := filepath.Join(s.dataDir, "backups", preRestoreName)
	if err := database.BackupDatabase(ctx, s.db, preRestorePath); err != nil {
		return nil, fmt.Errorf("creando respaldo de seguridad previo a restauración: %w", err)
	}

	tablesRestored, err := s.replaceDatabaseContents(ctx, tmpDBPath)
	if err != nil {
		return nil, err
	}

	// Restaurar imágenes locales.
	if s.imagesDir != "" {
		if err := os.MkdirAll(s.imagesDir, 0o755); err != nil {
			return nil, fmt.Errorf("asegurando carpeta de imágenes: %w", err)
		}
		if existing, err := os.ReadDir(s.imagesDir); err == nil {
			for _, e := range existing {
				if !e.IsDir() {
					_ = os.Remove(filepath.Join(s.imagesDir, e.Name()))
				}
			}
		}
		for _, base := range extractedImages {
			data, err := os.ReadFile(filepath.Join(tmpImagesDir, base))
			if err != nil {
				return nil, fmt.Errorf("leyendo imagen extraída %s: %w", base, err)
			}
			if err := os.WriteFile(filepath.Join(s.imagesDir, base), data, 0o644); err != nil {
				return nil, fmt.Errorf("restaurando imagen %s: %w", base, err)
			}
		}
	}

	return &RestoreSummary{
		TablesRestored:       tablesRestored,
		ImagesRestored:       len(extractedImages),
		PreRestoreBackupPath: preRestorePath,
	}, nil
}

func (s *Service) replaceDatabaseContents(ctx context.Context, srcDBPath string) (int, error) {
	// PRAGMA foreign_keys solo surte efecto fuera de una transacción.
	if _, err := s.db.ExecContext(ctx, "PRAGMA foreign_keys = OFF;"); err != nil {
		return 0, fmt.Errorf("desactivando foreign_keys: %w", err)
	}
	defer func() {
		_, _ = s.db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
	}()

	escaped := strings.ReplaceAll(filepath.Clean(srcDBPath), "'", "''")
	if _, err := s.db.ExecContext(ctx, fmt.Sprintf("ATTACH DATABASE '%s' AS restore_src;", escaped)); err != nil {
		return 0, fmt.Errorf("adjuntando BD de respaldo: %w", err)
	}
	defer func() {
		_, _ = s.db.ExecContext(ctx, "DETACH DATABASE restore_src;")
	}()

	mainTables, err := listUserTables(ctx, s.db, "main")
	if err != nil {
		return 0, err
	}
	srcTableSet, err := listUserTableSet(ctx, s.db, "restore_src")
	if err != nil {
		return 0, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("iniciando transacción de restauración: %w", err)
	}
	defer tx.Rollback()

	for _, tbl := range mainTables {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`DELETE FROM main."%s"`, tbl)); err != nil {
			return 0, fmt.Errorf("limpiando tabla %s: %w", tbl, err)
		}
	}

	restoredCount := 0
	for _, tbl := range mainTables {
		if !srcTableSet[tbl] {
			continue
		}
		commonCols, err := commonTableColumns(ctx, tx, tbl)
		if err != nil {
			return 0, err
		}
		if len(commonCols) == 0 {
			continue
		}
		colList := strings.Join(commonCols, ", ")
		q := fmt.Sprintf(`INSERT INTO main."%s" (%s) SELECT %s FROM restore_src."%s"`, tbl, colList, colList, tbl)
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return 0, fmt.Errorf("copiando tabla %s: %w", tbl, err)
		}
		restoredCount++
	}

	// Sincronizar sqlite_sequence si existe en ambas.
	if hasTableTx(ctx, tx, "main", "sqlite_sequence") && hasTableTx(ctx, tx, "restore_src", "sqlite_sequence") {
		_, _ = tx.ExecContext(ctx, `DELETE FROM main.sqlite_sequence`)
		_, _ = tx.ExecContext(ctx, `INSERT INTO main.sqlite_sequence (name, seq) SELECT name, seq FROM restore_src.sqlite_sequence`)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("confirmando restauración de BD: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, "PRAGMA foreign_keys = ON;"); err != nil {
		return 0, fmt.Errorf("reactivando foreign_keys: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, "PRAGMA foreign_key_check;")
	if err != nil {
		return 0, fmt.Errorf("verificando integridad referencial: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		return 0, fmt.Errorf("%w: se detectaron llaves foráneas inconsistentes tras restaurar", ErrInvalidBackup)
	}

	return restoredCount, nil
}

func validateZipPath(name string) error {
	if name == "" || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) || strings.Contains(name, `\`) {
		return fmt.Errorf("%w: ruta inválida en zip: %q", ErrInvalidBackup, name)
	}
	parts := strings.Split(name, "/")
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return fmt.Errorf("%w: ruta insegura en zip: %q", ErrInvalidBackup, name)
		}
	}
	if len(parts) == 1 {
		return nil
	}
	if len(parts) == 2 && parts[0] == "images" {
		return nil
	}
	return fmt.Errorf("%w: profundidad no permitida en zip: %q", ErrInvalidBackup, name)
}

func readZipFileLimited(f *zip.File, maxBytes int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("archivo %s excede el límite permitido", f.Name)
	}
	return data, nil
}

func writeZipEntry(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return fmt.Errorf("creando entrada zip %s: %w", name, err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("escribiendo entrada zip %s: %w", name, err)
	}
	return nil
}

func listUserTables(ctx context.Context, db *sql.DB, schema string) ([]string, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf(
		`SELECT name FROM %s.sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%%' ORDER BY name ASC`, schema,
	))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

func listUserTableSet(ctx context.Context, db *sql.DB, schema string) (map[string]bool, error) {
	list, err := listUserTables(ctx, db, schema)
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(list))
	for _, t := range list {
		set[t] = true
	}
	return set, nil
}

func commonTableColumns(ctx context.Context, tx *sql.Tx, table string) ([]string, error) {
	mainCols, err := tableColumnsTx(ctx, tx, "main", table)
	if err != nil {
		return nil, err
	}
	srcCols, err := tableColumnsTx(ctx, tx, "restore_src", table)
	if err != nil {
		return nil, err
	}
	srcSet := make(map[string]bool, len(srcCols))
	for _, c := range srcCols {
		srcSet[c] = true
	}
	var common []string
	for _, c := range mainCols {
		if srcSet[c] {
			common = append(common, fmt.Sprintf(`"%s"`, c))
		}
	}
	return common, nil
}

func tableColumnsTx(ctx context.Context, tx *sql.Tx, schema, table string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, fmt.Sprintf(`PRAGMA %s.table_info("%s")`, schema, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

func hasTableTx(ctx context.Context, tx *sql.Tx, schema, table string) bool {
	var count int
	if err := tx.QueryRowContext(ctx, fmt.Sprintf(
		`SELECT COUNT(*) FROM %s.sqlite_master WHERE type = 'table' AND name = ?1`, schema,
	), table).Scan(&count); err != nil {
		return false
	}
	return count > 0
}
