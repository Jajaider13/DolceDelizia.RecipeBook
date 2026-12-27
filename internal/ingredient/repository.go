package ingredient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/units"
)

const ingredientColumns = `
	id, nombre, unidad_base, tipo, precio_compra, cantidad_compra, unidad_compra,
	merma_pct, costo_unitario_estimado, proveedor, precio_updated_at, created_at`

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
	var precioUpdatedRaw sql.NullString
	var createdRaw string
	err := row.Scan(
		&ing.ID,
		&ing.Nombre,
		&ing.UnidadBase,
		&ing.Tipo,
		&ing.PrecioCompra,
		&ing.CantidadCompra,
		&ing.UnidadCompra,
		&ing.MermaPct,
		&ing.CostoUnitarioEstimado,
		&ing.Proveedor,
		&precioUpdatedRaw,
		&createdRaw,
	)
	if err != nil {
		return ing, err
	}
	if precioUpdatedRaw.Valid && precioUpdatedRaw.String != "" {
		if t, parseErr := database.ParseTime(precioUpdatedRaw.String); parseErr == nil {
			ing.PrecioUpdatedAt = &t
		}
	}
	if createdRaw != "" {
		if t, parseErr := database.ParseTime(createdRaw); parseErr == nil {
			ing.CreatedAt = t
		}
	}
	ing.hydrateCost()
	return ing, nil
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (*Ingredient, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción create ingredient: %w", err)
	}
	defer tx.Rollback()

	cost, isEst, hasCost := ComputeUnitBaseCost(
		input.UnidadBase,
		input.PrecioCompra,
		input.CantidadCompra,
		input.UnidadCompra,
		input.MermaPct,
		input.CostoUnitarioEstimado,
	)

	var query string
	if hasCost && cost > 0 {
		query = `
			INSERT INTO ingredientes (
				nombre, unidad_base, tipo, precio_compra, cantidad_compra, unidad_compra,
				merma_pct, costo_unitario_estimado, proveedor, precio_updated_at
			)
			VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
			RETURNING ` + ingredientColumns
	} else {
		query = `
			INSERT INTO ingredientes (
				nombre, unidad_base, tipo, precio_compra, cantidad_compra, unidad_compra,
				merma_pct, costo_unitario_estimado, proveedor
			)
			VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9)
			RETURNING ` + ingredientColumns
	}

	ing, err := scanIngredient(tx.QueryRowContext(ctx, query,
		input.Nombre,
		input.UnidadBase,
		input.Tipo,
		input.PrecioCompra,
		input.CantidadCompra,
		input.UnidadCompra,
		input.MermaPct,
		input.CostoUnitarioEstimado,
		input.Proveedor,
	))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("creando ingrediente %s", input.Nombre))
	}

	if hasCost && cost > 0 {
		if err := insertPriceHistoryTx(ctx, tx, int64(ing.ID), ing.PrecioCompra, ing.CantidadCompra, ing.UnidadCompra, ing.MermaPct, cost, isEst, ing.Proveedor, input.PrecioNotas); err != nil {
			return nil, fmt.Errorf("registrando historial de precio inicial: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando creación de ingrediente %s: %w", input.Nombre, err)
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

func (r *Repository) Update(ctx context.Context, id int64, prev *Ingredient, input UpdateInput) (*Ingredient, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción update ingredient %d: %w", id, err)
	}
	defer tx.Rollback()

	const query = `
		UPDATE ingredientes
		SET
			nombre                  = COALESCE(?1, nombre),
			unidad_base             = COALESCE(?2, unidad_base),
			tipo                    = COALESCE(?3, tipo),
			precio_compra           = COALESCE(?4, precio_compra),
			cantidad_compra         = COALESCE(?5, cantidad_compra),
			unidad_compra           = COALESCE(?6, unidad_compra),
			merma_pct               = COALESCE(?7, merma_pct),
			costo_unitario_estimado = COALESCE(?8, costo_unitario_estimado),
			proveedor               = COALESCE(?9, proveedor)
		WHERE id = ?10
		RETURNING ` + ingredientColumns

	ing, err := scanIngredient(tx.QueryRowContext(ctx, query,
		input.Nombre,
		input.UnidadBase,
		input.Tipo,
		input.PrecioCompra,
		input.CantidadCompra,
		input.UnidadCompra,
		input.MermaPct,
		input.CostoUnitarioEstimado,
		input.Proveedor,
		id,
	))
	if err != nil {
		return nil, mapError(err, fmt.Sprintf("actualizando ingrediente %d", id))
	}

	pricingChanged := prev == nil ||
		!almostEqual(prev.PrecioCompra, ing.PrecioCompra) ||
		!almostEqual(prev.CantidadCompra, ing.CantidadCompra) ||
		prev.UnidadCompra != ing.UnidadCompra ||
		!almostEqual(prev.MermaPct, ing.MermaPct) ||
		!almostEqual(prev.CostoUnitarioEstimado, ing.CostoUnitarioEstimado) ||
		prev.UnidadBase != ing.UnidadBase ||
		(input.PrecioNotas != nil && *input.PrecioNotas != "")

	if pricingChanged && ing.TienePrecio {
		const touchUpdated = `
			UPDATE ingredientes
			SET precio_updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
			WHERE id = ?1
			RETURNING ` + ingredientColumns

		ing, err = scanIngredient(tx.QueryRowContext(ctx, touchUpdated, id))
		if err != nil {
			return nil, fmt.Errorf("actualizando fecha de precio de ingrediente %d: %w", id, err)
		}

		notas := ""
		if input.PrecioNotas != nil {
			notas = *input.PrecioNotas
		}
		if err := insertPriceHistoryTx(
			ctx,
			tx,
			int64(ing.ID),
			ing.PrecioCompra,
			ing.CantidadCompra,
			ing.UnidadCompra,
			ing.MermaPct,
			ing.CostoPorUnidadBase,
			ing.PrecioEsEstimado,
			ing.Proveedor,
			notas,
		); err != nil {
			return nil, fmt.Errorf("registrando historial de precio de ingrediente %d: %w", id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando actualización de ingrediente %d: %w", id, err)
	}

	return &ing, nil
}

func (r *Repository) ListPriceHistory(ctx context.Context, ingredienteID int64, limit int) ([]PriceHistoryEntry, error) {
	const query = `
		SELECT id, ingrediente_id, precio_compra, cantidad_compra, unidad_compra,
		       merma_pct, costo_por_unidad_base, es_estimado, proveedor, notas, registrado_at
		FROM ingrediente_precios
		WHERE ingrediente_id = ?1
		ORDER BY registrado_at DESC, id DESC
		LIMIT ?2`

	rows, err := r.db.QueryContext(ctx, query, ingredienteID, limit)
	if err != nil {
		return nil, fmt.Errorf("listando historial de precios de ingrediente %d: %w", ingredienteID, err)
	}
	defer rows.Close()

	entries := make([]PriceHistoryEntry, 0, limit)
	for rows.Next() {
		var e PriceHistoryEntry
		var estInt int
		var regRaw string
		if err := rows.Scan(
			&e.ID,
			&e.IngredienteID,
			&e.PrecioCompra,
			&e.CantidadCompra,
			&e.UnidadCompra,
			&e.MermaPct,
			&e.CostoPorUnidadBase,
			&estInt,
			&e.Proveedor,
			&e.Notas,
			&regRaw,
		); err != nil {
			return nil, fmt.Errorf("escaneando historial de precio: %w", err)
		}
		e.EsEstimado = estInt != 0
		if regRaw != "" {
			if t, parseErr := database.ParseTime(regRaw); parseErr == nil {
				e.RegistradoAt = t
			}
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Calcular variación porcentual frente al registro anterior (lista ordenada DESC).
	for i := 0; i < len(entries)-1; i++ {
		prevCost := entries[i+1].CostoPorUnidadBase
		if prevCost > 0 {
			pct := units.Round2(((entries[i].CostoPorUnidadBase - prevCost) / prevCost) * 100)
			entries[i].VariacionPct = &pct
		}
	}

	return entries, nil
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

func insertPriceHistoryTx(
	ctx context.Context,
	tx *sql.Tx,
	ingredienteID int64,
	precioCompra, cantidadCompra float64,
	unidadCompra string,
	mermaPct, costoBase float64,
	esEstimado bool,
	proveedor, notas string,
) error {
	estInt := 0
	if esEstimado {
		estInt = 1
	}
	const q = `
		INSERT INTO ingrediente_precios (
			ingrediente_id, precio_compra, cantidad_compra, unidad_compra,
			merma_pct, costo_por_unidad_base, es_estimado, proveedor, notas
		)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9)`
	_, err := tx.ExecContext(ctx, q,
		ingredienteID,
		precioCompra,
		cantidadCompra,
		unidadCompra,
		mermaPct,
		costoBase,
		estInt,
		proveedor,
		notas,
	)
	return err
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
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
