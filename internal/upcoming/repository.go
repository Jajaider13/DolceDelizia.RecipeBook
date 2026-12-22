package upcoming

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"DolceDelizia.RecipeBook/internal/database"
)

const selectUpcomingColumns = `
	p.id, p.titulo, p.descripcion, p.fecha_objetivo, p.estado,
	p.receta_id, COALESCE(r.nombre, ''), p.etiquetas, p.created_at, p.updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanCreation(row rowScanner) (Creation, error) {
	var c Creation
	var recID sql.NullInt64
	var recName sql.NullString
	var tagsRaw, createdRaw, updatedRaw string

	err := row.Scan(
		&c.ID,
		&c.Titulo,
		&c.Descripcion,
		&c.FechaObjetivo,
		&c.Estado,
		&recID,
		&recName,
		&tagsRaw,
		&createdRaw,
		&updatedRaw,
	)
	if err != nil {
		return c, err
	}
	if recID.Valid {
		v := recID.Int64
		c.RecetaID = &v
	}
	if recName.Valid {
		c.RecetaNombre = recName.String
	}
	c.Etiquetas = make([]string, 0)
	if tagsRaw != "" {
		var parsed []string
		if unmarshalErr := json.Unmarshal([]byte(tagsRaw), &parsed); unmarshalErr == nil && parsed != nil {
			c.Etiquetas = parsed
		}
	}
	if createdRaw != "" {
		if t, parseErr := database.ParseTime(createdRaw); parseErr == nil {
			c.CreatedAt = t
		}
	}
	if updatedRaw != "" {
		if t, parseErr := database.ParseTime(updatedRaw); parseErr == nil {
			c.UpdatedAt = t
		}
	}
	return c, nil
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (*Creation, error) {
	tags := input.Etiquetas
	if tags == nil {
		tags = make([]string, 0)
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return nil, fmt.Errorf("serializando etiquetas: %w", err)
	}

	const query = `
		INSERT INTO proximas_creaciones (titulo, descripcion, fecha_objetivo, estado, receta_id, etiquetas)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6)`

	res, err := r.db.ExecContext(ctx, query,
		input.Titulo,
		input.Descripcion,
		input.FechaObjetivo,
		string(input.Estado),
		input.RecetaID,
		string(tagsJSON),
	)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("creando próxima creación %s", input.Titulo))
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obteniendo id de próxima creación: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Creation, error) {
	const query = `
		SELECT ` + selectUpcomingColumns + `
		FROM proximas_creaciones p
		LEFT JOIN recetas r ON r.id = p.receta_id
		WHERE p.id = ?1`

	c, err := scanCreation(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("obteniendo próxima creación %d", id))
	}
	return &c, nil
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]Creation, error) {
	var conds []string
	var args []any

	if params.Estado != "" {
		args = append(args, params.Estado)
		conds = append(conds, fmt.Sprintf("p.estado = ?%d", len(args)))
	}
	if params.Query != "" {
		args = append(args, "%"+strings.ToLower(params.Query)+"%")
		conds = append(conds, fmt.Sprintf("(LOWER(p.titulo) LIKE ?%d OR LOWER(p.descripcion) LIKE ?%d OR LOWER(p.etiquetas) LIKE ?%d)", len(args), len(args), len(args)))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	args = append(args, params.Limit, params.Offset)
	query := fmt.Sprintf(`
		SELECT %s
		FROM proximas_creaciones p
		LEFT JOIN recetas r ON r.id = p.receta_id
		%s
		ORDER BY
			CASE p.estado
				WHEN 'en_proceso' THEN 1
				WHEN 'planificado' THEN 2
				WHEN 'idea' THEN 3
				ELSE 4
			END ASC,
			CASE WHEN p.fecha_objetivo = '' THEN 1 ELSE 0 END ASC,
			p.fecha_objetivo ASC,
			p.created_at DESC,
			p.id DESC
		LIMIT ?%d OFFSET ?%d`, selectUpcomingColumns, where, len(args)-1, len(args))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listando próximas creaciones: %w", err)
	}
	defer rows.Close()

	items := make([]Creation, 0, params.Limit)
	for rows.Next() {
		item, err := scanCreation(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando próxima creación: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterando próximas creaciones: %w", err)
	}
	return items, nil
}

func (r *Repository) Update(ctx context.Context, id int64, input UpdateInput) (*Creation, error) {
	sets := []string{"updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')"}
	var args []any

	if input.Titulo != nil {
		args = append(args, *input.Titulo)
		sets = append(sets, fmt.Sprintf("titulo = ?%d", len(args)))
	}
	if input.Descripcion != nil {
		args = append(args, *input.Descripcion)
		sets = append(sets, fmt.Sprintf("descripcion = ?%d", len(args)))
	}
	if input.FechaObjetivo != nil {
		args = append(args, *input.FechaObjetivo)
		sets = append(sets, fmt.Sprintf("fecha_objetivo = ?%d", len(args)))
	}
	if input.Estado != nil {
		args = append(args, string(*input.Estado))
		sets = append(sets, fmt.Sprintf("estado = ?%d", len(args)))
	}
	if input.ClearRecetaID {
		sets = append(sets, "receta_id = NULL")
	} else if input.RecetaID != nil {
		args = append(args, *input.RecetaID)
		sets = append(sets, fmt.Sprintf("receta_id = ?%d", len(args)))
	}
	if input.Etiquetas != nil {
		tags := *input.Etiquetas
		if tags == nil {
			tags = make([]string, 0)
		}
		tagsJSON, err := json.Marshal(tags)
		if err != nil {
			return nil, fmt.Errorf("serializando etiquetas: %w", err)
		}
		args = append(args, string(tagsJSON))
		sets = append(sets, fmt.Sprintf("etiquetas = ?%d", len(args)))
	}

	args = append(args, id)
	query := fmt.Sprintf(`UPDATE proximas_creaciones SET %s WHERE id = ?%d`, strings.Join(sets, ", "), len(args))

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando próxima creación %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificando filas actualizadas de próxima creación %d: %w", id, err)
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM proximas_creaciones WHERE id = ?1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapError(err, fmt.Sprintf("eliminando próxima creación %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificando filas eliminadas de próxima creación %d: %w", id, err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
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
