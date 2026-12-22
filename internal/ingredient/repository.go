package ingredient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"DolceDelizia.RecipeBook/internal/database"
)

const ingredientColumns = `id, nombre, unidad_base, created_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanIngredient(row rowScanner) (Ingredient, error) {
	var ing Ingredient
	var createdRaw string
	err := row.Scan(
		&ing.ID,
		&ing.Nombre,
		&ing.UnidadBase,
		&createdRaw,
	)
	if err != nil {
		return ing, err
	}
	if createdRaw != "" {
		if t, parseErr := database.ParseTime(createdRaw); parseErr == nil {
			ing.CreatedAt = t
		}
	}
	return ing, nil
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (*Ingredient, error) {
	const query = `
		INSERT INTO ingredientes (nombre, unidad_base)
		VALUES (?1, ?2)
		RETURNING ` + ingredientColumns

	ing, err := scanIngredient(r.db.QueryRowContext(ctx, query, input.Nombre, input.UnidadBase))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("creando ingrediente %s", input.Nombre))
	}

	return &ing, nil
}

func (r *Repository) List(ctx context.Context, params PaginateParams) ([]Ingredient, error) {
	if params.Limit <= 0 || params.Limit > 500 {
		params.Limit = 200
	}
	if params.Offset < 0 {
		params.Offset = 0
	}

	const query = `
		SELECT ` + ingredientColumns + `
		FROM ingredientes
		ORDER BY nombre ASC
		LIMIT ?1 OFFSET ?2`

	rows, err := r.db.QueryContext(ctx, query, params.Limit, params.Offset)
	if err != nil {
		return nil, fmt.Errorf("listando ingredientes: %w", err)
	}
	defer rows.Close()

	items := make([]Ingredient, 0, params.Limit)
	for rows.Next() {
		ing, err := scanIngredient(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando ingrediente: %w", err)
		}
		items = append(items, ing)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterando ingredientes: %w", err)
	}

	return items, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Ingredient, error) {
	const query = `
		SELECT ` + ingredientColumns + `
		FROM ingredientes
		WHERE id = ?1`

	ing, err := scanIngredient(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("obteniendo ingrediente %d", id))
	}

	return &ing, nil
}

func (r *Repository) Update(ctx context.Context, id int64, input UpdateInput) (*Ingredient, error) {
	const query = `
	UPDATE ingredientes
	SET nombre = COALESCE(?1, nombre), unidad_base = COALESCE(?2, unidad_base)
	WHERE id = ?3
	RETURNING ` + ingredientColumns

	ing, err := scanIngredient(r.db.QueryRowContext(ctx, query, input.Nombre, input.UnidadBase, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando ingrediente %d", id))
	}

	return &ing, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM ingredientes WHERE id = ?1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapError(err, fmt.Sprintf("eliminando ingrediente %d", id))
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificando filas eliminadas de ingrediente %d: %w", id, err)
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
	case database.IsUniqueViolation(err):
		return ErrAlreadyExists
	case database.IsForeignKeyViolation(err):
		return ErrInUse
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
