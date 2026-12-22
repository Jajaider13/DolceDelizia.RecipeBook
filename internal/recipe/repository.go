package recipe

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"DolceDelizia.RecipeBook/internal/database"
)

const recipeColumns = `id, nombre, descripcion, clasificacion, rendimiento_base, unidad_rendimiento, imagen_path, es_favorita, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanRecipe(row rowScanner) (Recipe, error) {
	var rec Recipe
	var favInt int
	var createdRaw, updatedRaw string
	err := row.Scan(
		&rec.ID,
		&rec.Nombre,
		&rec.Descripcion,
		&rec.Clasificacion,
		&rec.RendimientoBase,
		&rec.UnidadRendimiento,
		&rec.ImagenPath,
		&favInt,
		&createdRaw,
		&updatedRaw,
	)
	if err != nil {
		return rec, err
	}
	rec.EsFavorita = favInt != 0
	if rec.ImagenPath != "" {
		rec.ImagenURL = "/media/" + rec.ImagenPath
	}
	if createdRaw != "" {
		if t, parseErr := database.ParseTime(createdRaw); parseErr == nil {
			rec.CreatedAt = t
		}
	}
	if updatedRaw != "" {
		if t, parseErr := database.ParseTime(updatedRaw); parseErr == nil {
			rec.UpdatedAt = t
		}
	}
	return rec, nil
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (*Recipe, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción create recipe: %w", err)
	}
	defer tx.Rollback()

	const insertRecipe = `
		INSERT INTO recetas (nombre, descripcion, clasificacion, rendimiento_base, unidad_rendimiento, es_favorita)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6)
		RETURNING ` + recipeColumns

	rec, err := scanRecipe(tx.QueryRowContext(ctx, insertRecipe,
		input.Nombre,
		input.Descripcion,
		input.Clasificacion,
		input.RendimientoBase,
		input.UnidadRendimiento,
		boolToInt(input.EsFavorita),
	))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("creando receta %s", input.Nombre))
	}

	if err := replaceIngredients(ctx, tx, rec.ID, input.Ingredientes); err != nil {
		return nil, mapError(err, fmt.Sprintf("insertando ingredientes de receta %d", rec.ID))
	}
	if err := replaceSubRecipes(ctx, tx, rec.ID, input.SubRecetas); err != nil {
		return nil, mapError(err, fmt.Sprintf("insertando sub-recetas de receta %d", rec.ID))
	}
	if err := replaceSteps(ctx, tx, rec.ID, input.Pasos); err != nil {
		return nil, mapError(err, fmt.Sprintf("insertando pasos de receta %d", rec.ID))
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando transacción create recipe %d: %w", rec.ID, err)
	}

	rec.Ingredientes = input.Ingredientes
	rec.SubRecetas = input.SubRecetas
	rec.Pasos = input.Pasos

	return &rec, nil
}

func (r *Repository) List(ctx context.Context, params PaginateParams) ([]Recipe, error) {
	favFilter := -1
	if params.Favorita != nil {
		favFilter = boolToInt(*params.Favorita)
	}

	const query = `
		SELECT ` + recipeColumns + `
		FROM recetas
		WHERE (?1 = '' OR clasificacion = ?1)
		  AND (?2 = -1 OR es_favorita = ?2)
		ORDER BY nombre ASC
		LIMIT ?3 OFFSET ?4`

	rows, err := r.db.QueryContext(ctx, query, params.Clasificacion, favFilter, params.Limit, params.Offset)
	if err != nil {
		return nil, fmt.Errorf("listando recetas: %w", err)
	}
	defer rows.Close()

	items := make([]Recipe, 0, params.Limit)
	for rows.Next() {
		rec, err := scanRecipe(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando receta: %w", err)
		}
		items = append(items, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterando recetas: %w", err)
	}

	return items, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Recipe, error) {
	const query = `
		SELECT ` + recipeColumns + `
		FROM recetas
		WHERE id = ?1`

	rec, err := scanRecipe(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("obteniendo receta %d", id))
	}

	if rec.Ingredientes, err = r.getIngredients(ctx, id); err != nil {
		return nil, err
	}
	if rec.SubRecetas, err = r.getSubRecipes(ctx, id); err != nil {
		return nil, err
	}
	if rec.Pasos, err = r.getSteps(ctx, id); err != nil {
		return nil, err
	}

	return &rec, nil
}

func (r *Repository) Update(ctx context.Context, id int64, input UpdateInput) (*Recipe, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción update recipe %d: %w", id, err)
	}
	defer tx.Rollback()

	const query = `
		UPDATE recetas
		SET
			nombre             = COALESCE(?1, nombre),
			descripcion        = COALESCE(?2, descripcion),
			clasificacion      = COALESCE(?3, clasificacion),
			rendimiento_base   = COALESCE(?4, rendimiento_base),
			unidad_rendimiento = COALESCE(?5, unidad_rendimiento),
			es_favorita        = COALESCE(?6, es_favorita),
			updated_at         = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?7
		RETURNING ` + recipeColumns

	rec, err := scanRecipe(tx.QueryRowContext(ctx, query,
		input.Nombre,
		input.Descripcion,
		input.Clasificacion,
		input.RendimientoBase,
		input.UnidadRendimiento,
		nullableBoolToInt(input.EsFavorita),
		id,
	))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando receta %d", id))
	}

	if input.Ingredientes != nil {
		if err := replaceIngredients(ctx, tx, id, *input.Ingredientes); err != nil {
			return nil, mapError(err, fmt.Sprintf("actualizando ingredientes de receta %d", id))
		}
	}
	if input.SubRecetas != nil {
		if err := replaceSubRecipes(ctx, tx, id, *input.SubRecetas); err != nil {
			return nil, mapError(err, fmt.Sprintf("actualizando sub-recetas de receta %d", id))
		}
	}
	if input.Pasos != nil {
		if err := replaceSteps(ctx, tx, id, *input.Pasos); err != nil {
			return nil, mapError(err, fmt.Sprintf("actualizando pasos de receta %d", id))
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando transacción update recipe %d: %w", id, err)
	}

	return r.GetByID(ctx, rec.ID)
}

func (r *Repository) SetImagePath(ctx context.Context, id int64, filename string) (*Recipe, error) {
	const query = `
		UPDATE recetas
		SET imagen_path = ?1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?2
		RETURNING ` + recipeColumns

	rec, err := scanRecipe(r.db.QueryRowContext(ctx, query, filename, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando imagen de receta %d", id))
	}

	return r.GetByID(ctx, rec.ID)
}

func (r *Repository) SetFavorite(ctx context.Context, id int64, fav bool) (*Recipe, error) {
	const query = `
		UPDATE recetas
		SET es_favorita = ?1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?2
		RETURNING ` + recipeColumns

	rec, err := scanRecipe(r.db.QueryRowContext(ctx, query, boolToInt(fav), id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando favorito de receta %d", id))
	}

	return r.GetByID(ctx, rec.ID)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullableBoolToInt(b *bool) *int {
	if b == nil {
		return nil
	}
	v := boolToInt(*b)
	return &v
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM recetas WHERE id = ?1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		if database.IsForeignKeyViolation(err) {
			return ErrInUse
		}
		return mapError(err, fmt.Sprintf("eliminando receta %d", id))
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificando filas eliminadas de receta %d: %w", id, err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// --- Helpers internos de relaciones ---

func replaceIngredients(ctx context.Context, tx *sql.Tx, recipeID int64, items []RecipeIngredient) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM receta_ingredientes WHERE receta_id = ?1`, recipeID); err != nil {
		return err
	}
	const insert = `
		INSERT INTO receta_ingredientes (receta_id, ingrediente_id, cantidad, unidad, notas)
		VALUES (?1, ?2, ?3, ?4, ?5)`

	for _, item := range items {
		if _, err := tx.ExecContext(ctx, insert, recipeID, item.IngredienteID, item.Cantidad, item.Unidad, item.Notas); err != nil {
			return err
		}
	}
	return nil
}

func replaceSubRecipes(ctx context.Context, tx *sql.Tx, recipeID int64, items []RecipeSubRecipe) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM receta_subrecetas WHERE receta_id = ?1`, recipeID); err != nil {
		return err
	}
	const insert = `
		INSERT INTO receta_subrecetas (receta_id, subreceta_id, cantidad, notas)
		VALUES (?1, ?2, ?3, ?4)`

	for _, item := range items {
		if _, err := tx.ExecContext(ctx, insert, recipeID, item.SubRecetaID, item.Cantidad, item.Notas); err != nil {
			return err
		}
	}
	return nil
}

func replaceSteps(ctx context.Context, tx *sql.Tx, recipeID int64, steps []RecipeStep) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM receta_pasos WHERE receta_id = ?1`, recipeID); err != nil {
		return err
	}
	const insert = `
		INSERT INTO receta_pasos (receta_id, orden, instruccion)
		VALUES (?1, ?2, ?3)`

	for _, step := range steps {
		if _, err := tx.ExecContext(ctx, insert, recipeID, step.Orden, step.Instruccion); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) getIngredients(ctx context.Context, recipeID int64) ([]RecipeIngredient, error) {
	const query = `
		SELECT ingrediente_id, cantidad, unidad, COALESCE(notas, '')
		FROM receta_ingredientes
		WHERE receta_id = ?1
		ORDER BY ingrediente_id ASC`

	rows, err := r.db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo ingredientes de receta %d: %w", recipeID, err)
	}
	defer rows.Close()

	var items []RecipeIngredient
	for rows.Next() {
		var item RecipeIngredient
		if err := rows.Scan(&item.IngredienteID, &item.Cantidad, &item.Unidad, &item.Notas); err != nil {
			return nil, fmt.Errorf("escaneando ingrediente de receta %d: %w", recipeID, err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) getSubRecipes(ctx context.Context, recipeID int64) ([]RecipeSubRecipe, error) {
	const query = `
		SELECT subreceta_id, cantidad, COALESCE(notas, '')
		FROM receta_subrecetas
		WHERE receta_id = ?1
		ORDER BY subreceta_id ASC`

	rows, err := r.db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo sub-recetas de receta %d: %w", recipeID, err)
	}
	defer rows.Close()

	var items []RecipeSubRecipe
	for rows.Next() {
		var item RecipeSubRecipe
		if err := rows.Scan(&item.SubRecetaID, &item.Cantidad, &item.Notas); err != nil {
			return nil, fmt.Errorf("escaneando sub-receta de receta %d: %w", recipeID, err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) getSteps(ctx context.Context, recipeID int64) ([]RecipeStep, error) {
	const query = `
		SELECT orden, instruccion
		FROM receta_pasos
		WHERE receta_id = ?1
		ORDER BY orden ASC`

	rows, err := r.db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo pasos de receta %d: %w", recipeID, err)
	}
	defer rows.Close()

	var steps []RecipeStep
	for rows.Next() {
		var step RecipeStep
		if err := rows.Scan(&step.Orden, &step.Instruccion); err != nil {
			return nil, fmt.Errorf("escaneando paso de receta %d: %w", recipeID, err)
		}
		steps = append(steps, step)
	}
	return steps, rows.Err()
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
		return ErrDependency
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
