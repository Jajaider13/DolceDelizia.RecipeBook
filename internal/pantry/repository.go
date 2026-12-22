package pantry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"DolceDelizia.RecipeBook/internal/database"
)

const selectPantryColumns = `
	d.id, d.ingrediente_id, COALESCE(i.nombre, ''), d.nombre, d.categoria,
	d.cantidad, d.unidad, d.punto_reorden, d.notas, d.created_at, d.updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanItem(row rowScanner) (Item, error) {
	var item Item
	var ingID sql.NullInt64
	var ingName sql.NullString
	var createdRaw, updatedRaw string

	err := row.Scan(
		&item.ID,
		&ingID,
		&ingName,
		&item.Nombre,
		&item.Categoria,
		&item.Cantidad,
		&item.Unidad,
		&item.PuntoReorden,
		&item.Notas,
		&createdRaw,
		&updatedRaw,
	)
	if err != nil {
		return item, err
	}
	if ingID.Valid {
		v := ingID.Int64
		item.IngredienteID = &v
	}
	if ingName.Valid {
		item.IngredienteNombre = ingName.String
	}
	item.EnStock = item.Cantidad > 0
	item.StockBajo = item.PuntoReorden > 0 && item.Cantidad <= item.PuntoReorden
	if createdRaw != "" {
		if t, parseErr := database.ParseTime(createdRaw); parseErr == nil {
			item.CreatedAt = t
		}
	}
	if updatedRaw != "" {
		if t, parseErr := database.ParseTime(updatedRaw); parseErr == nil {
			item.UpdatedAt = t
		}
	}
	return item, nil
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (*Item, error) {
	const query = `
		INSERT INTO despensa_items (ingrediente_id, nombre, categoria, cantidad, unidad, punto_reorden, notas)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7)`

	res, err := r.db.ExecContext(ctx, query,
		input.IngredienteID,
		input.Nombre,
		input.Categoria,
		input.Cantidad,
		input.Unidad,
		input.PuntoReorden,
		input.Notas,
	)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("creando item de despensa %s", input.Nombre))
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obteniendo id de item de despensa: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Item, error) {
	const query = `
		SELECT ` + selectPantryColumns + `
		FROM despensa_items d
		LEFT JOIN ingredientes i ON i.id = d.ingrediente_id
		WHERE d.id = ?1`

	item, err := scanItem(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("obteniendo item de despensa %d", id))
	}
	return &item, nil
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]Item, error) {
	var conds []string
	var args []any

	if params.Categoria != "" {
		args = append(args, params.Categoria)
		conds = append(conds, fmt.Sprintf("d.categoria = ?%d", len(args)))
	}
	if params.InStock != nil {
		if *params.InStock {
			conds = append(conds, "d.cantidad > 0")
		} else {
			conds = append(conds, "d.cantidad <= 0")
		}
	}
	if params.LowStock {
		conds = append(conds, "d.punto_reorden > 0 AND d.cantidad <= d.punto_reorden")
	}
	if params.Query != "" {
		args = append(args, "%"+strings.ToLower(params.Query)+"%")
		conds = append(conds, fmt.Sprintf("(LOWER(d.nombre) LIKE ?%d OR LOWER(d.notas) LIKE ?%d)", len(args), len(args)))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	args = append(args, params.Limit, params.Offset)
	query := fmt.Sprintf(`
		SELECT %s
		FROM despensa_items d
		LEFT JOIN ingredientes i ON i.id = d.ingrediente_id
		%s
		ORDER BY d.nombre ASC, d.id ASC
		LIMIT ?%d OFFSET ?%d`, selectPantryColumns, where, len(args)-1, len(args))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listando despensa: %w", err)
	}
	defer rows.Close()

	items := make([]Item, 0, params.Limit)
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando item de despensa: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterando despensa: %w", err)
	}
	return items, nil
}

func (r *Repository) Update(ctx context.Context, id int64, input UpdateInput) (*Item, error) {
	sets := []string{"updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')"}
	var args []any

	if input.ClearIngredienteID {
		sets = append(sets, "ingrediente_id = NULL")
	} else if input.IngredienteID != nil {
		args = append(args, *input.IngredienteID)
		sets = append(sets, fmt.Sprintf("ingrediente_id = ?%d", len(args)))
	}
	if input.Nombre != nil {
		args = append(args, *input.Nombre)
		sets = append(sets, fmt.Sprintf("nombre = ?%d", len(args)))
	}
	if input.Categoria != nil {
		args = append(args, *input.Categoria)
		sets = append(sets, fmt.Sprintf("categoria = ?%d", len(args)))
	}
	if input.Cantidad != nil {
		args = append(args, *input.Cantidad)
		sets = append(sets, fmt.Sprintf("cantidad = ?%d", len(args)))
	}
	if input.Unidad != nil {
		args = append(args, *input.Unidad)
		sets = append(sets, fmt.Sprintf("unidad = ?%d", len(args)))
	}
	if input.PuntoReorden != nil {
		args = append(args, *input.PuntoReorden)
		sets = append(sets, fmt.Sprintf("punto_reorden = ?%d", len(args)))
	}
	if input.Notas != nil {
		args = append(args, *input.Notas)
		sets = append(sets, fmt.Sprintf("notas = ?%d", len(args)))
	}

	args = append(args, id)
	query := fmt.Sprintf(`UPDATE despensa_items SET %s WHERE id = ?%d`, strings.Join(sets, ", "), len(args))

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando item de despensa %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificando filas actualizadas de despensa %d: %w", id, err)
	}
	if affected == 0 {
		return nil, ErrNotFound
	}

	return r.GetByID(ctx, id)
}

func (r *Repository) SetQuantity(ctx context.Context, id int64, qty float64) (*Item, error) {
	const query = `
		UPDATE despensa_items
		SET cantidad = ?1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?2`

	res, err := r.db.ExecContext(ctx, query, qty, id)
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("ajustando cantidad de despensa %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificando filas ajustadas de despensa %d: %w", id, err)
	}
	if affected == 0 {
		return nil, ErrNotFound
	}

	return r.GetByID(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM despensa_items WHERE id = ?1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapError(err, fmt.Sprintf("eliminando item de despensa %d", id))
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificando filas eliminadas de despensa %d: %w", id, err)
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
