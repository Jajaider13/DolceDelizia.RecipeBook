package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/units"
)

const orderColumns = `
	id, codigo, cliente_id, cliente_nombre, cliente_telefono, estado,
	fecha_entrega, hora_entrega, tipo_entrega, direccion_entrega,
	tematica, dedicatoria, imagen_referencia_path, notas,
	subtotal_cop, descuento_cop, total_cop, costo_estimado_cop, ganancia_estimada_cop,
	created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func scanOrder(row rowScanner) (Order, error) {
	var o Order
	var clienteID sql.NullInt64
	var createdRaw, updatedRaw string
	err := row.Scan(
		&o.ID,
		&o.Codigo,
		&clienteID,
		&o.ClienteNombre,
		&o.ClienteTelefono,
		&o.Estado,
		&o.FechaEntrega,
		&o.HoraEntrega,
		&o.TipoEntrega,
		&o.DireccionEntrega,
		&o.Tematica,
		&o.Dedicatoria,
		&o.ImagenReferenciaPath,
		&o.Notas,
		&o.SubtotalCOP,
		&o.DescuentoCOP,
		&o.TotalCOP,
		&o.CostoEstimadoCOP,
		&o.GananciaEstimadaCOP,
		&createdRaw,
		&updatedRaw,
	)
	if err != nil {
		return o, err
	}
	if clienteID.Valid {
		v := clienteID.Int64
		o.ClienteID = &v
	}
	if o.ImagenReferenciaPath != "" {
		o.ImagenReferenciaURL = "/media/" + o.ImagenReferenciaPath
	}
	if createdRaw != "" {
		if t, err := database.ParseTime(createdRaw); err == nil {
			o.CreatedAt = t
		}
	}
	if updatedRaw != "" {
		if t, err := database.ParseTime(updatedRaw); err == nil {
			o.UpdatedAt = t
		}
	}
	o.Items = []OrderItem{}
	o.Pagos = []OrderPayment{}
	return o, nil
}

func hydratePaymentSummary(o *Order) {
	paid := 0.0
	for _, p := range o.Pagos {
		paid += p.MontoCOP
	}
	o.TotalPagadoCOP = math.Round(paid)
	o.SaldoPendienteCOP = math.Max(0, math.Round(o.TotalCOP-o.TotalPagadoCOP))
	switch {
	case o.TotalPagadoCOP <= 0:
		o.EstadoPago = PaymentStatusPendiente
	case o.SaldoPendienteCOP <= 0:
		o.EstadoPago = PaymentStatusPagado
	default:
		o.EstadoPago = PaymentStatusParcial
	}
}

func (r *Repository) Create(ctx context.Context, o Order) (*Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción create order: %w", err)
	}
	defer tx.Rollback()

	var maxID int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM pedidos`).Scan(&maxID); err != nil {
		return nil, fmt.Errorf("calculando código de pedido: %w", err)
	}
	nextSeq := maxID + 1
	codigo := fmt.Sprintf("PED-%04d", nextSeq)
	for {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM pedidos WHERE codigo = ?1`, codigo).Scan(&exists); err != nil {
			return nil, err
		}
		if exists == 0 {
			break
		}
		nextSeq++
		codigo = fmt.Sprintf("PED-%04d", nextSeq)
	}

	const insertOrder = `
		INSERT INTO pedidos (
			codigo, cliente_id, cliente_nombre, cliente_telefono, estado,
			fecha_entrega, hora_entrega, tipo_entrega, direccion_entrega,
			tematica, dedicatoria, notas,
			subtotal_cop, descuento_cop, total_cop, costo_estimado_cop, ganancia_estimada_cop
		)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12, ?13, ?14, ?15, ?16, ?17)
		RETURNING ` + orderColumns

	created, err := scanOrder(tx.QueryRowContext(ctx, insertOrder,
		codigo,
		o.ClienteID,
		o.ClienteNombre,
		o.ClienteTelefono,
		o.Estado,
		o.FechaEntrega,
		o.HoraEntrega,
		o.TipoEntrega,
		o.DireccionEntrega,
		o.Tematica,
		o.Dedicatoria,
		o.Notas,
		o.SubtotalCOP,
		o.DescuentoCOP,
		o.TotalCOP,
		o.CostoEstimadoCOP,
		o.GananciaEstimadaCOP,
	))
	if err != nil {
		return nil, fmt.Errorf("creando pedido: %w", err)
	}

	if err := replaceItemsTx(ctx, tx, created.ID, o.Items); err != nil {
		return nil, fmt.Errorf("insertando ítems del pedido %d: %w", created.ID, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando pedido %d: %w", created.ID, err)
	}

	return r.GetByID(ctx, created.ID)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Order, error) {
	const query = `SELECT ` + orderColumns + ` FROM pedidos WHERE id = ?1`
	o, err := scanOrder(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("obteniendo pedido %d: %w", id, err)
	}

	if o.Items, err = r.getItems(ctx, o.ID); err != nil {
		return nil, err
	}
	if o.Pagos, err = r.getPayments(ctx, o.ID); err != nil {
		return nil, err
	}
	hydratePaymentSummary(&o)
	return &o, nil
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]Order, error) {
	const query = `
		SELECT ` + orderColumns + `
		FROM pedidos
		WHERE (?1 = '' OR estado = ?1)
		  AND (?2 = 0 OR cliente_id = ?2)
		  AND (?3 = '' OR (fecha_entrega <> '' AND fecha_entrega >= ?3))
		  AND (?4 = '' OR (fecha_entrega <> '' AND fecha_entrega <= ?4))
		ORDER BY
			CASE WHEN fecha_entrega = '' THEN 1 ELSE 0 END ASC,
			fecha_entrega ASC,
			hora_entrega ASC,
			id DESC
		LIMIT ?5 OFFSET ?6`

	rows, err := r.db.QueryContext(ctx, query, params.Estado, params.ClienteID, params.FromDate, params.ToDate, params.Limit, params.Offset)
	if err != nil {
		return nil, fmt.Errorf("listando pedidos: %w", err)
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando pedido: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	normQ := units.NormalizeText(params.Query)
	out := make([]Order, 0, len(orders))
	for i := range orders {
		items, err := r.getItems(ctx, orders[i].ID)
		if err != nil {
			return nil, err
		}
		pagos, err := r.getPayments(ctx, orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
		orders[i].Pagos = pagos
		hydratePaymentSummary(&orders[i])

		if normQ != "" {
			haystack := units.NormalizeText(
				orders[i].Codigo + " " + orders[i].ClienteNombre + " " + orders[i].Tematica + " " + orders[i].Notas,
			)
			if !strings.Contains(haystack, normQ) {
				continue
			}
		}
		out = append(out, orders[i])
	}

	return out, nil
}

func (r *Repository) Update(ctx context.Context, o Order, replaceItems bool) (*Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción update order %d: %w", o.ID, err)
	}
	defer tx.Rollback()

	const query = `
		UPDATE pedidos
		SET
			cliente_id            = ?1,
			cliente_nombre        = ?2,
			cliente_telefono      = ?3,
			estado                = ?4,
			fecha_entrega         = ?5,
			hora_entrega          = ?6,
			tipo_entrega          = ?7,
			direccion_entrega     = ?8,
			tematica              = ?9,
			dedicatoria           = ?10,
			notas                 = ?11,
			subtotal_cop          = ?12,
			descuento_cop         = ?13,
			total_cop             = ?14,
			costo_estimado_cop    = ?15,
			ganancia_estimada_cop = ?16,
			updated_at            = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?17`

	res, err := tx.ExecContext(ctx, query,
		o.ClienteID,
		o.ClienteNombre,
		o.ClienteTelefono,
		o.Estado,
		o.FechaEntrega,
		o.HoraEntrega,
		o.TipoEntrega,
		o.DireccionEntrega,
		o.Tematica,
		o.Dedicatoria,
		o.Notas,
		o.SubtotalCOP,
		o.DescuentoCOP,
		o.TotalCOP,
		o.CostoEstimadoCOP,
		o.GananciaEstimadaCOP,
		o.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("actualizando pedido %d: %w", o.ID, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, ErrNotFound
	}

	if replaceItems {
		if err := replaceItemsTx(ctx, tx, o.ID, o.Items); err != nil {
			return nil, fmt.Errorf("actualizando ítems de pedido %d: %w", o.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando update order %d: %w", o.ID, err)
	}

	return r.GetByID(ctx, o.ID)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM pedidos WHERE id = ?1`, id)
	if err != nil {
		return fmt.Errorf("eliminando pedido %d: %w", id, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) AddPayment(ctx context.Context, orderID int64, in AddPaymentInput) (*Order, error) {
	const q = `
		INSERT INTO pedido_pagos (pedido_id, monto_cop, metodo, referencia, notas)
		VALUES (?1, ?2, ?3, ?4, ?5)`
	if _, err := r.db.ExecContext(ctx, q, orderID, in.MontoCOP, in.Metodo, in.Referencia, in.Notas); err != nil {
		return nil, fmt.Errorf("registrando pago en pedido %d: %w", orderID, err)
	}
	_, _ = r.db.ExecContext(ctx, `UPDATE pedidos SET updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?1`, orderID)
	return r.GetByID(ctx, orderID)
}

func (r *Repository) DeletePayment(ctx context.Context, orderID, paymentID int64) (*Order, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM pedido_pagos WHERE id = ?1 AND pedido_id = ?2`, paymentID, orderID)
	if err != nil {
		return nil, fmt.Errorf("eliminando pago %d de pedido %d: %w", paymentID, orderID, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, ErrNotFound
	}
	_, _ = r.db.ExecContext(ctx, `UPDATE pedidos SET updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?1`, orderID)
	return r.GetByID(ctx, orderID)
}

func (r *Repository) SetItemExecution(ctx context.Context, orderID, itemID, executionID int64, advanceToInProduction bool) (*Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`UPDATE pedido_items SET ejecucion_id = ?1 WHERE id = ?2 AND pedido_id = ?3`,
		executionID, itemID, orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("vinculando ejecución %d al ítem %d: %w", executionID, itemID, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, ErrNotFound
	}

	if advanceToInProduction {
		_, err = tx.ExecContext(ctx,
			`UPDATE pedidos SET estado = 'en_produccion', updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?1`,
			orderID,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, orderID)
}

func (r *Repository) SetImagePath(ctx context.Context, id int64, filename string) (*Order, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE pedidos SET imagen_referencia_path = ?1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?2`,
		filename, id,
	)
	if err != nil {
		return nil, fmt.Errorf("actualizando imagen de pedido %d: %w", id, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func replaceItemsTx(ctx context.Context, tx *sql.Tx, orderID int64, items []OrderItem) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM pedido_items WHERE pedido_id = ?1`, orderID); err != nil {
		return err
	}
	const q = `
		INSERT INTO pedido_items (
			pedido_id, tipo, receta_id, nombre, factor, cantidad, unidad,
			costo_operativo_cop, precio_unitario_cop, subtotal_cop, ejecucion_id, notas
		)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12)`
	for _, it := range items {
		if _, err := tx.ExecContext(ctx, q,
			orderID,
			it.Tipo,
			it.RecetaID,
			it.Nombre,
			it.Factor,
			it.Cantidad,
			it.Unidad,
			it.CostoOperativoCOP,
			it.PrecioUnitarioCOP,
			it.SubtotalCOP,
			it.EjecucionID,
			it.Notas,
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) getItems(ctx context.Context, orderID int64) ([]OrderItem, error) {
	const q = `
		SELECT id, pedido_id, tipo, receta_id, nombre, factor, cantidad, unidad,
		       costo_operativo_cop, precio_unitario_cop, subtotal_cop, ejecucion_id, notas
		FROM pedido_items
		WHERE pedido_id = ?1
		ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo ítems de pedido %d: %w", orderID, err)
	}
	defer rows.Close()

	items := make([]OrderItem, 0)
	for rows.Next() {
		var it OrderItem
		var recID, execID sql.NullInt64
		if err := rows.Scan(
			&it.ID, &it.PedidoID, &it.Tipo, &recID, &it.Nombre, &it.Factor,
			&it.Cantidad, &it.Unidad, &it.CostoOperativoCOP, &it.PrecioUnitarioCOP,
			&it.SubtotalCOP, &execID, &it.Notas,
		); err != nil {
			return nil, err
		}
		if recID.Valid {
			v := recID.Int64
			it.RecetaID = &v
		}
		if execID.Valid {
			v := execID.Int64
			it.EjecucionID = &v
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *Repository) getPayments(ctx context.Context, orderID int64) ([]OrderPayment, error) {
	const q = `
		SELECT id, pedido_id, monto_cop, metodo, referencia, notas, pagado_at
		FROM pedido_pagos
		WHERE pedido_id = ?1
		ORDER BY pagado_at DESC, id DESC`
	rows, err := r.db.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo pagos de pedido %d: %w", orderID, err)
	}
	defer rows.Close()

	pagos := make([]OrderPayment, 0)
	for rows.Next() {
		var p OrderPayment
		var rawTime string
		if err := rows.Scan(&p.ID, &p.PedidoID, &p.MontoCOP, &p.Metodo, &p.Referencia, &p.Notas, &rawTime); err != nil {
			return nil, err
		}
		if rawTime != "" {
			if t, err := database.ParseTime(rawTime); err == nil {
				p.PagadoAt = t
			}
		}
		pagos = append(pagos, p)
	}
	return pagos, rows.Err()
}
