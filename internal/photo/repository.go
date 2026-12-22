package photo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"DolceDelizia.RecipeBook/internal/database"
)

const selectPhotoColumns = `
	f.id, f.titulo, f.descripcion, f.receta_id, COALESCE(r.nombre, ''), f.imagen_path, f.created_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanPhoto(row rowScanner) (Photo, error) {
	var p Photo
	var recID sql.NullInt64
	var recName sql.NullString
	var createdRaw string

	err := row.Scan(
		&p.ID,
		&p.Titulo,
		&p.Descripcion,
		&recID,
		&recName,
		&p.ImagenPath,
		&createdRaw,
	)
	if err != nil {
		return p, err
	}
	if recID.Valid {
		v := recID.Int64
		p.RecetaID = &v
	}
	if recName.Valid {
		p.RecetaNombre = recName.String
	}
	if p.ImagenPath != "" {
		p.ImagenURL = "/media/" + p.ImagenPath
	}
	if createdRaw != "" {
		if t, parseErr := database.ParseTime(createdRaw); parseErr == nil {
			p.CreatedAt = t
		}
	}
	return p, nil
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (*Photo, error) {
	const query = `
		INSERT INTO fotos (titulo, descripcion, receta_id, imagen_path)
		VALUES (?1, ?2, ?3, ?4)`

	res, err := r.db.ExecContext(ctx, query,
		input.Titulo,
		input.Descripcion,
		input.RecetaID,
		input.ImagenPath,
	)
	if err != nil {
		return nil, mapError(err, "creando foto en galería")
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obteniendo id de foto: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Photo, error) {
	const query = `
		SELECT ` + selectPhotoColumns + `
		FROM fotos f
		LEFT JOIN recetas r ON r.id = f.receta_id
		WHERE f.id = ?1`

	p, err := scanPhoto(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("obteniendo foto %d", id))
	}
	return &p, nil
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]Photo, error) {
	var conds []string
	var args []any

	if params.RecetaID > 0 {
		args = append(args, params.RecetaID)
		conds = append(conds, fmt.Sprintf("f.receta_id = ?%d", len(args)))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	args = append(args, params.Limit, params.Offset)
	query := fmt.Sprintf(`
		SELECT %s
		FROM fotos f
		LEFT JOIN recetas r ON r.id = f.receta_id
		%s
		ORDER BY f.created_at DESC, f.id DESC
		LIMIT ?%d OFFSET ?%d`, selectPhotoColumns, where, len(args)-1, len(args))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listando fotos: %w", err)
	}
	defer rows.Close()

	items := make([]Photo, 0, params.Limit)
	for rows.Next() {
		item, err := scanPhoto(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando foto: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterando fotos: %w", err)
	}
	return items, nil
}

func (r *Repository) Update(ctx context.Context, id int64, input UpdateInput) (*Photo, error) {
	var sets []string
	var args []any

	if input.Titulo != nil {
		args = append(args, *input.Titulo)
		sets = append(sets, fmt.Sprintf("titulo = ?%d", len(args)))
	}
	if input.Descripcion != nil {
		args = append(args, *input.Descripcion)
		sets = append(sets, fmt.Sprintf("descripcion = ?%d", len(args)))
	}
	if input.ClearRecetaID {
		sets = append(sets, "receta_id = NULL")
	} else if input.RecetaID != nil {
		args = append(args, *input.RecetaID)
		sets = append(sets, fmt.Sprintf("receta_id = ?%d", len(args)))
	}

	args = append(args, id)
	query := fmt.Sprintf(`UPDATE fotos SET %s WHERE id = ?%d`, strings.Join(sets, ", "), len(args))

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando foto %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificando filas actualizadas de foto %d: %w", id, err)
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM fotos WHERE id = ?1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapError(err, fmt.Sprintf("eliminando foto %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificando filas eliminadas de foto %d: %w", id, err)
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
