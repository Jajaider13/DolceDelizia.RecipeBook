package note

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"DolceDelizia.RecipeBook/internal/database"
)

const selectNoteColumns = `
	n.id, n.titulo, n.contenido, n.etiqueta, n.receta_id, COALESCE(r.nombre, ''), n.fijada, n.created_at, n.updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanNote(row rowScanner) (Note, error) {
	var n Note
	var recID sql.NullInt64
	var recName sql.NullString
	var fijadaInt int
	var createdRaw, updatedRaw string

	err := row.Scan(
		&n.ID,
		&n.Titulo,
		&n.Contenido,
		&n.Etiqueta,
		&recID,
		&recName,
		&fijadaInt,
		&createdRaw,
		&updatedRaw,
	)
	if err != nil {
		return n, err
	}
	if recID.Valid {
		v := recID.Int64
		n.RecetaID = &v
	}
	if recName.Valid {
		n.RecetaNombre = recName.String
	}
	n.Fijada = fijadaInt != 0
	if createdRaw != "" {
		if t, parseErr := database.ParseTime(createdRaw); parseErr == nil {
			n.CreatedAt = t
		}
	}
	if updatedRaw != "" {
		if t, parseErr := database.ParseTime(updatedRaw); parseErr == nil {
			n.UpdatedAt = t
		}
	}
	return n, nil
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (*Note, error) {
	const query = `
		INSERT INTO notas (titulo, contenido, etiqueta, receta_id, fijada)
		VALUES (?1, ?2, ?3, ?4, ?5)`

	res, err := r.db.ExecContext(ctx, query,
		input.Titulo,
		input.Contenido,
		input.Etiqueta,
		input.RecetaID,
		boolToInt(input.Fijada),
	)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("creando nota %s", input.Titulo))
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obteniendo id de nota: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Note, error) {
	const query = `
		SELECT ` + selectNoteColumns + `
		FROM notas n
		LEFT JOIN recetas r ON r.id = n.receta_id
		WHERE n.id = ?1`

	n, err := scanNote(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("obteniendo nota %d", id))
	}
	return &n, nil
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]Note, error) {
	var conds []string
	var args []any

	if params.Etiqueta != "" {
		args = append(args, strings.ToLower(params.Etiqueta))
		conds = append(conds, fmt.Sprintf("LOWER(n.etiqueta) = ?%d", len(args)))
	}
	if params.Fijada != nil {
		args = append(args, boolToInt(*params.Fijada))
		conds = append(conds, fmt.Sprintf("n.fijada = ?%d", len(args)))
	}
	if params.RecetaID > 0 {
		args = append(args, params.RecetaID)
		conds = append(conds, fmt.Sprintf("n.receta_id = ?%d", len(args)))
	}
	if params.Query != "" {
		args = append(args, "%"+strings.ToLower(params.Query)+"%")
		conds = append(conds, fmt.Sprintf("(LOWER(n.titulo) LIKE ?%d OR LOWER(n.contenido) LIKE ?%d OR LOWER(n.etiqueta) LIKE ?%d)", len(args), len(args), len(args)))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	args = append(args, params.Limit, params.Offset)
	query := fmt.Sprintf(`
		SELECT %s
		FROM notas n
		LEFT JOIN recetas r ON r.id = n.receta_id
		%s
		ORDER BY n.fijada DESC, n.updated_at DESC, n.id DESC
		LIMIT ?%d OFFSET ?%d`, selectNoteColumns, where, len(args)-1, len(args))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listando notas: %w", err)
	}
	defer rows.Close()

	items := make([]Note, 0, params.Limit)
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando nota: %w", err)
		}
		items = append(items, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterando notas: %w", err)
	}
	return items, nil
}

func (r *Repository) Update(ctx context.Context, id int64, input UpdateInput) (*Note, error) {
	sets := []string{"updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')"}
	var args []any

	if input.Titulo != nil {
		args = append(args, *input.Titulo)
		sets = append(sets, fmt.Sprintf("titulo = ?%d", len(args)))
	}
	if input.Contenido != nil {
		args = append(args, *input.Contenido)
		sets = append(sets, fmt.Sprintf("contenido = ?%d", len(args)))
	}
	if input.Etiqueta != nil {
		args = append(args, *input.Etiqueta)
		sets = append(sets, fmt.Sprintf("etiqueta = ?%d", len(args)))
	}
	if input.ClearRecetaID {
		sets = append(sets, "receta_id = NULL")
	} else if input.RecetaID != nil {
		args = append(args, *input.RecetaID)
		sets = append(sets, fmt.Sprintf("receta_id = ?%d", len(args)))
	}
	if input.Fijada != nil {
		args = append(args, boolToInt(*input.Fijada))
		sets = append(sets, fmt.Sprintf("fijada = ?%d", len(args)))
	}

	args = append(args, id)
	query := fmt.Sprintf(`UPDATE notas SET %s WHERE id = ?%d`, strings.Join(sets, ", "), len(args))

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando nota %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificando filas actualizadas de nota %d: %w", id, err)
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM notas WHERE id = ?1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapError(err, fmt.Sprintf("eliminando nota %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificando filas eliminadas de nota %d: %w", id, err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func mapError(err error, op string) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrNotFound
	case database.IsForeignKeyViolation(err):
		return ErrDependency
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
