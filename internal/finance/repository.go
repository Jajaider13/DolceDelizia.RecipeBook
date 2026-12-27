package finance

import (
	"context"
	"database/sql"
	"fmt"

	"DolceDelizia.RecipeBook/internal/database"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateExpense(ctx context.Context, in CreateExpenseInput) (*Expense, error) {
	fijoInt := 0
	if in.EsFijo {
		fijoInt = 1
	}
	const q = `
		INSERT INTO gastos (fecha, concepto, categoria, monto_cop, es_fijo, notas)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6)
		RETURNING id, fecha, concepto, categoria, monto_cop, es_fijo, notas, created_at`

	var e Expense
	var fijo int
	var createdRaw string
	if err := r.db.QueryRowContext(ctx, q,
		in.Fecha, in.Concepto, in.Categoria, in.MontoCOP, fijoInt, in.Notas,
	).Scan(&e.ID, &e.Fecha, &e.Concepto, &e.Categoria, &e.MontoCOP, &fijo, &e.Notas, &createdRaw); err != nil {
		return nil, fmt.Errorf("creando gasto: %w", err)
	}
	e.EsFijo = fijo != 0
	if createdRaw != "" {
		if t, err := database.ParseTime(createdRaw); err == nil {
			e.CreatedAt = t
		}
	}
	return &e, nil
}

func (r *Repository) ListExpenses(ctx context.Context, p ListExpensesParams) ([]Expense, error) {
	const q = `
		SELECT id, fecha, concepto, categoria, monto_cop, es_fijo, notas, created_at
		FROM gastos
		WHERE (?1 = '' OR substr(fecha, 1, 7) = ?1)
		  AND (?2 = '' OR categoria = ?2)
		ORDER BY fecha DESC, id DESC
		LIMIT ?3 OFFSET ?4`

	rows, err := r.db.QueryContext(ctx, q, p.Month, p.Categoria, p.Limit, p.Offset)
	if err != nil {
		return nil, fmt.Errorf("listando gastos: %w", err)
	}
	defer rows.Close()

	out := make([]Expense, 0)
	for rows.Next() {
		var e Expense
		var fijo int
		var createdRaw string
		if err := rows.Scan(&e.ID, &e.Fecha, &e.Concepto, &e.Categoria, &e.MontoCOP, &fijo, &e.Notas, &createdRaw); err != nil {
			return nil, err
		}
		e.EsFijo = fijo != 0
		if createdRaw != "" {
			if t, err := database.ParseTime(createdRaw); err == nil {
				e.CreatedAt = t
			}
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) DeleteExpense(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM gastos WHERE id = ?1`, id)
	if err != nil {
		return fmt.Errorf("eliminando gasto %d: %w", id, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) PaymentsByMethodForMonth(ctx context.Context, month string) (float64, map[string]float64, error) {
	const q = `
		SELECT pp.metodo, COALESCE(SUM(pp.monto_cop), 0)
		FROM pedido_pagos pp
		JOIN pedidos p ON p.id = pp.pedido_id
		WHERE p.estado <> 'cancelado'
		  AND substr(pp.pagado_at, 1, 7) = ?1
		GROUP BY pp.metodo`

	rows, err := r.db.QueryContext(ctx, q, month)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()

	byMethod := make(map[string]float64)
	total := 0.0
	for rows.Next() {
		var method string
		var sum float64
		if err := rows.Scan(&method, &sum); err != nil {
			return 0, nil, err
		}
		byMethod[method] = sum
		total += sum
	}
	return total, byMethod, rows.Err()
}

func (r *Repository) TotalHistoricalPayments(ctx context.Context) (float64, error) {
	const q = `
		SELECT COALESCE(SUM(pp.monto_cop), 0)
		FROM pedido_pagos pp
		JOIN pedidos p ON p.id = pp.pedido_id
		WHERE p.estado <> 'cancelado'`
	var total float64
	if err := r.db.QueryRowContext(ctx, q).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

type monthOrdersAgg struct {
	VentasTotales    float64
	CantidadPedidos  int
	Entregados       int
	CostoEstimado    float64
	GananciaEstimada float64
	PagadoEnEsos     float64
}

func (r *Repository) OrdersForMonth(ctx context.Context, month string) (monthOrdersAgg, error) {
	const q = `
		SELECT
			COALESCE(SUM(p.total_cop), 0),
			COUNT(p.id),
			COALESCE(SUM(CASE WHEN p.estado = 'entregado' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(p.costo_estimado_cop), 0),
			COALESCE(SUM(p.ganancia_estimada_cop), 0),
			COALESCE(SUM((SELECT COALESCE(SUM(pp.monto_cop), 0) FROM pedido_pagos pp WHERE pp.pedido_id = p.id)), 0)
		FROM pedidos p
		WHERE p.estado <> 'cancelado'
		  AND (
			(p.fecha_entrega <> '' AND substr(p.fecha_entrega, 1, 7) = ?1)
			OR (p.fecha_entrega = '' AND substr(p.created_at, 1, 7) = ?1)
		  )`

	var agg monthOrdersAgg
	if err := r.db.QueryRowContext(ctx, q, month).Scan(
		&agg.VentasTotales,
		&agg.CantidadPedidos,
		&agg.Entregados,
		&agg.CostoEstimado,
		&agg.GananciaEstimada,
		&agg.PagadoEnEsos,
	); err != nil {
		return agg, err
	}
	return agg, nil
}

func (r *Repository) ExpensesSummaryForMonth(ctx context.Context, month string) (fixed, variable float64, byCat []CategoryTotal, err error) {
	const q1 = `
		SELECT
			COALESCE(SUM(CASE WHEN es_fijo = 1 THEN monto_cop ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN es_fijo = 0 THEN monto_cop ELSE 0 END), 0)
		FROM gastos
		WHERE substr(fecha, 1, 7) = ?1`
	if err = r.db.QueryRowContext(ctx, q1, month).Scan(&fixed, &variable); err != nil {
		return 0, 0, nil, err
	}

	const q2 = `
		SELECT categoria, COALESCE(SUM(monto_cop), 0)
		FROM gastos
		WHERE substr(fecha, 1, 7) = ?1
		GROUP BY categoria
		ORDER BY SUM(monto_cop) DESC`
	rows, err := r.db.QueryContext(ctx, q2, month)
	if err != nil {
		return 0, 0, nil, err
	}
	defer rows.Close()

	byCat = make([]CategoryTotal, 0)
	for rows.Next() {
		var ct CategoryTotal
		if err := rows.Scan(&ct.Categoria, &ct.TotalCOP); err != nil {
			return 0, 0, nil, err
		}
		byCat = append(byCat, ct)
	}
	return fixed, variable, byCat, rows.Err()
}

func (r *Repository) TotalEquipmentExpenses(ctx context.Context) (float64, error) {
	var total float64
	if err := r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(monto_cop), 0) FROM gastos WHERE categoria = 'equipos'`).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}
