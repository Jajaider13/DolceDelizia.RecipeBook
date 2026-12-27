package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/recipe"
	"DolceDelizia.RecipeBook/internal/units"
)

const executionColumns = `
	id, receta_id, estado, factor, rendimiento_esperado, unidad_rendimiento,
	rendimiento_real, varianza_pct, notas, snapshot, costo_snapshot, started_at, completed_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanExecution(row rowScanner) (Execution, error) {
	var ex Execution
	var rawSnapshot string
	var rawCostSnapshot string
	var startedRaw string
	var completedRaw sql.NullString

	err := row.Scan(
		&ex.ID,
		&ex.RecetaID,
		&ex.Estado,
		&ex.Factor,
		&ex.RendimientoEsperado,
		&ex.UnidadRendimiento,
		&ex.RendimientoReal,
		&ex.VarianzaPct,
		&ex.Notas,
		&rawSnapshot,
		&rawCostSnapshot,
		&startedRaw,
		&completedRaw,
	)
	if err != nil {
		return ex, err
	}

	if err := json.Unmarshal([]byte(rawSnapshot), &ex.Snapshot); err != nil {
		return ex, fmt.Errorf("deserializando snapshot de ejecución %d: %w", ex.ID, err)
	}
	if strings.TrimSpace(rawCostSnapshot) != "" {
		var cs CostSnapshot
		if err := json.Unmarshal([]byte(rawCostSnapshot), &cs); err == nil {
			ex.CostoSnapshot = &cs
		}
	}

	if startedRaw != "" {
		if t, parseErr := database.ParseTime(startedRaw); parseErr == nil {
			ex.StartedAt = t
		}
	}
	if completedRaw.Valid && completedRaw.String != "" {
		if t, parseErr := database.ParseTime(completedRaw.String); parseErr == nil {
			ex.CompletedAt = &t
		}
	}

	return ex, nil
}

func (r *Repository) Create(ctx context.Context, ex Execution) (*Execution, error) {
	rawSnapshot, err := json.Marshal(ex.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("serializando snapshot: %w", err)
	}
	rawCost := ""
	if ex.CostoSnapshot != nil {
		if b, mErr := json.Marshal(ex.CostoSnapshot); mErr == nil {
			rawCost = string(b)
		}
	}

	const query = `
		INSERT INTO ejecuciones (
			receta_id, estado, factor, rendimiento_esperado, unidad_rendimiento, notas, snapshot, costo_snapshot
		)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8)
		RETURNING ` + executionColumns

	created, err := scanExecution(r.db.QueryRowContext(ctx, query,
		ex.RecetaID,
		ex.Estado,
		ex.Factor,
		ex.RendimientoEsperado,
		ex.UnidadRendimiento,
		ex.Notas,
		string(rawSnapshot),
		rawCost,
	))
	if err != nil {
		return nil, fmt.Errorf("creando ejecución: %w", err)
	}

	return &created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Execution, error) {
	const query = `SELECT ` + executionColumns + ` FROM ejecuciones WHERE id = ?1`

	ex, err := scanExecution(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("obteniendo ejecución %d: %w", id, err)
	}

	return &ex, nil
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]Execution, error) {
	const query = `
		SELECT ` + executionColumns + `
		FROM ejecuciones
		WHERE (?1 = 0 OR receta_id = ?1)
		  AND (?2 = '' OR estado = ?2)
		ORDER BY started_at DESC
		LIMIT ?3 OFFSET ?4`

	rows, err := r.db.QueryContext(ctx, query, params.RecetaID, params.Estado, params.Limit, params.Offset)
	if err != nil {
		return nil, fmt.Errorf("listando ejecuciones: %w", err)
	}
	defer rows.Close()

	items := make([]Execution, 0, params.Limit)
	for rows.Next() {
		ex, err := scanExecution(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando ejecución: %w", err)
		}
		items = append(items, ex)
	}

	return items, rows.Err()
}

func (r *Repository) Finish(ctx context.Context, id int64, estado Status, realYield, variance *float64, notas *string, costSnap *CostSnapshot) (*Execution, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción para cerrar ejecución %d: %w", id, err)
	}
	defer tx.Rollback()

	var rawCost *string
	if costSnap != nil {
		if b, mErr := json.Marshal(costSnap); mErr == nil {
			s := string(b)
			rawCost = &s
		}
	}

	const query = `
		UPDATE ejecuciones
		SET
			estado           = ?1,
			rendimiento_real = COALESCE(?2, rendimiento_real),
			varianza_pct     = COALESCE(?3, varianza_pct),
			notas            = COALESCE(?4, notas),
			costo_snapshot   = COALESCE(?5, costo_snapshot),
			completed_at     = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?6 AND estado = 'in_progress'
		RETURNING ` + executionColumns

	ex, err := scanExecution(tx.QueryRowContext(ctx, query, estado, realYield, variance, notas, rawCost, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidStatus
		}
		return nil, fmt.Errorf("cerrando ejecución %d: %w", id, err)
	}

	var deductions []StockDeduction
	if estado == StatusCompleted && len(ex.Snapshot.IngredientesConsolidados) > 0 {
		deductions, err = deductStockTx(ctx, tx, ex.Snapshot.IngredientesConsolidados)
		if err != nil {
			return nil, fmt.Errorf("descontando stock de despensa en ejecución %d: %w", id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando cierre de ejecución %d: %w", id, err)
	}

	ex.StockDeductions = deductions
	return &ex, nil
}

type pantryRow struct {
	id            int64
	ingredienteID *int64
	nombre        string
	cantidad      float64
	unidad        string
}

func deductStockTx(ctx context.Context, tx *sql.Tx, items []recipe.ConsolidatedIngredient) ([]StockDeduction, error) {
	ingNames := make(map[int64]string)
	ingRows, err := tx.QueryContext(ctx, `SELECT id, nombre FROM ingredientes`)
	if err != nil {
		return nil, fmt.Errorf("cargando nombres de ingredientes: %w", err)
	}
	for ingRows.Next() {
		var id int64
		var nombre string
		if err := ingRows.Scan(&id, &nombre); err != nil {
			ingRows.Close()
			return nil, fmt.Errorf("escaneando ingrediente: %w", err)
		}
		ingNames[id] = nombre
	}
	if err := ingRows.Err(); err != nil {
		ingRows.Close()
		return nil, err
	}
	ingRows.Close()

	pRows, err := tx.QueryContext(ctx, `
		SELECT id, ingrediente_id, nombre, cantidad, unidad
		FROM despensa_items
		ORDER BY cantidad DESC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("cargando items de despensa: %w", err)
	}
	var pantryItems []pantryRow
	for pRows.Next() {
		var row pantryRow
		var ingID sql.NullInt64
		if err := pRows.Scan(&row.id, &ingID, &row.nombre, &row.cantidad, &row.unidad); err != nil {
			pRows.Close()
			return nil, fmt.Errorf("escaneando item de despensa: %w", err)
		}
		if ingID.Valid {
			v := ingID.Int64
			row.ingredienteID = &v
		}
		pantryItems = append(pantryItems, row)
	}
	if err := pRows.Err(); err != nil {
		pRows.Close()
		return nil, err
	}
	pRows.Close()

	deductions := make([]StockDeduction, 0, len(items))

	for _, cons := range items {
		ingName := ingNames[cons.IngredienteID]
		if ingName == "" {
			ingName = fmt.Sprintf("Ingrediente #%d", cons.IngredienteID)
		}
		normIngName := units.NormalizeText(ingName)

		var matchedIdx []int
		for idx := range pantryItems {
			if pantryItems[idx].ingredienteID != nil && *pantryItems[idx].ingredienteID == cons.IngredienteID {
				matchedIdx = append(matchedIdx, idx)
			}
		}
		if len(matchedIdx) == 0 && normIngName != "" {
			for idx := range pantryItems {
				if units.NormalizeText(pantryItems[idx].nombre) == normIngName {
					matchedIdx = append(matchedIdx, idx)
				}
			}
		}

		required := units.Round2(cons.CantidadTotal)
		if len(matchedIdx) == 0 {
			deductions = append(deductions, StockDeduction{
				IngredienteID: cons.IngredienteID,
				Nombre:        ingName,
				Requerido:     required,
				Descontado:    0,
				Faltante:      required,
				Unidad:        cons.Unidad,
				Estado:        "not_found",
				Detalle:       "No registrado en despensa",
			})
			continue
		}

		remaining := cons.CantidadTotal
		deductedTotal := 0.0
		var incompatibleNotes []string

		for _, idx := range matchedIdx {
			item := &pantryItems[idx]
			if remaining <= 0.001 {
				break
			}
			neededInItemUnit, ok := units.Convert(remaining, cons.Unidad, item.unidad)
			if !ok {
				if item.cantidad > 0 {
					incompatibleNotes = append(incompatibleNotes, fmt.Sprintf("%g %s", units.Round2(item.cantidad), item.unidad))
				}
				continue
			}
			if item.cantidad <= 0 {
				continue
			}

			deductInItemUnit := math.Min(item.cantidad, neededInItemUnit)
			newQty := units.Round2(math.Max(0, item.cantidad-deductInItemUnit))

			if _, err := tx.ExecContext(ctx, `
				UPDATE despensa_items
				SET cantidad = ?1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
				WHERE id = ?2`, newQty, item.id); err != nil {
				return nil, fmt.Errorf("actualizando despensa_items %d: %w", item.id, err)
			}

			item.cantidad = newQty
			if deductedInReqUnit, convOK := units.Convert(deductInItemUnit, item.unidad, cons.Unidad); convOK {
				deductedTotal += deductedInReqUnit
				remaining = math.Max(0, remaining-deductedInReqUnit)
			}
		}

		deductedRounded := units.Round2(deductedTotal)
		remainingRounded := units.Round2(remaining)

		switch {
		case remaining <= 0.001:
			deductions = append(deductions, StockDeduction{
				IngredienteID: cons.IngredienteID,
				Nombre:        ingName,
				Requerido:     required,
				Descontado:    required,
				Unidad:        cons.Unidad,
				Estado:        "deducted",
			})
		case deductedTotal > 0:
			deductions = append(deductions, StockDeduction{
				IngredienteID: cons.IngredienteID,
				Nombre:        ingName,
				Requerido:     required,
				Descontado:    deductedRounded,
				Faltante:      remainingRounded,
				Unidad:        cons.Unidad,
				Estado:        "partial",
				Detalle:       fmt.Sprintf("Stock insuficiente (faltaron %g %s)", remainingRounded, cons.Unidad),
			})
		case len(incompatibleNotes) > 0:
			deductions = append(deductions, StockDeduction{
				IngredienteID: cons.IngredienteID,
				Nombre:        ingName,
				Requerido:     required,
				Descontado:    0,
				Faltante:      required,
				Unidad:        cons.Unidad,
				Estado:        "incompatible_unit",
				Detalle:       "En despensa: " + strings.Join(incompatibleNotes, " + "),
			})
		default:
			deductions = append(deductions, StockDeduction{
				IngredienteID: cons.IngredienteID,
				Nombre:        ingName,
				Requerido:     required,
				Descontado:    0,
				Faltante:      required,
				Unidad:        cons.Unidad,
				Estado:        "not_found",
				Detalle:       "Agotado en despensa",
			})
		}
	}

	return deductions, nil
}
