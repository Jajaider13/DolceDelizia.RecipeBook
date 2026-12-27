package client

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

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanClientWithStats(row rowScanner) (Client, error) {
	var c Client
	var createdRaw, updatedRaw string
	err := row.Scan(
		&c.ID,
		&c.Nombre,
		&c.Telefono,
		&c.Instagram,
		&c.Direccion,
		&c.Alergias,
		&c.Gustos,
		&c.Notas,
		&c.TotalPedidos,
		&c.TotalCompradoCOP,
		&c.UltimoPedidoFecha,
		&createdRaw,
		&updatedRaw,
	)
	if err != nil {
		return c, err
	}
	if createdRaw != "" {
		if t, err := database.ParseTime(createdRaw); err == nil {
			c.CreatedAt = t
		}
	}
	if updatedRaw != "" {
		if t, err := database.ParseTime(updatedRaw); err == nil {
			c.UpdatedAt = t
		}
	}
	c.FechasEspeciales = []SpecialDate{}
	return c, nil
}

const selectClientWithStats = `
	SELECT
		c.id,
		c.nombre,
		c.telefono,
		c.instagram,
		c.direccion,
		c.alergias,
		c.gustos,
		c.notas,
		COALESCE((SELECT COUNT(*) FROM pedidos p WHERE p.cliente_id = c.id AND p.estado <> 'cancelado'), 0) AS total_pedidos,
		COALESCE((SELECT SUM(p.total_cop) FROM pedidos p WHERE p.cliente_id = c.id AND p.estado <> 'cancelado'), 0) AS total_comprado_cop,
		COALESCE((SELECT MAX(CASE WHEN p.fecha_entrega <> '' THEN p.fecha_entrega ELSE substr(p.created_at, 1, 10) END) FROM pedidos p WHERE p.cliente_id = c.id AND p.estado <> 'cancelado'), '') AS ultimo_pedido_fecha,
		c.created_at,
		c.updated_at
	FROM clientes c`

func (r *Repository) Create(ctx context.Context, c Client) (*Client, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción create client: %w", err)
	}
	defer tx.Rollback()

	const insertClient = `
		INSERT INTO clientes (nombre, telefono, instagram, direccion, alergias, gustos, notas)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7)
		RETURNING id`

	var id int64
	if err := tx.QueryRowContext(ctx, insertClient,
		c.Nombre, c.Telefono, c.Instagram, c.Direccion, c.Alergias, c.Gustos, c.Notas,
	).Scan(&id); err != nil {
		return nil, fmt.Errorf("creando cliente: %w", err)
	}

	if err := replaceDatesTx(ctx, tx, id, c.FechasEspeciales); err != nil {
		return nil, fmt.Errorf("insertando fechas especiales del cliente %d: %w", id, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando creación de cliente %d: %w", id, err)
	}

	detail, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &detail.Client, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*ClientDetail, error) {
	const query = selectClientWithStats + ` WHERE c.id = ?1`
	c, err := scanClientWithStats(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("obteniendo cliente %d: %w", id, err)
	}

	dates, err := r.getDatesByClient(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	c.FechasEspeciales = dates

	orders, err := r.getOrderHistory(ctx, c.ID)
	if err != nil {
		return nil, err
	}

	return &ClientDetail{
		Client:  c,
		Pedidos: orders,
	}, nil
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]Client, error) {
	const query = selectClientWithStats + ` ORDER BY lower(c.nombre) ASC, c.id ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("listando clientes: %w", err)
	}
	defer rows.Close()

	var all []Client
	for rows.Next() {
		c, err := scanClientWithStats(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando cliente: %w", err)
		}
		all = append(all, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	datesByClient, err := r.getAllDatesGrouped(ctx)
	if err != nil {
		return nil, err
	}

	normQ := units.NormalizeText(params.Query)
	out := make([]Client, 0, len(all))
	for i := range all {
		if ds, ok := datesByClient[all[i].ID]; ok {
			all[i].FechasEspeciales = ds
		}
		if params.OnlyWithAllergies && strings.TrimSpace(all[i].Alergias) == "" {
			continue
		}
		if normQ != "" {
			haystack := units.NormalizeText(
				all[i].Nombre + " " + all[i].Telefono + " " + all[i].Instagram + " " + all[i].Alergias + " " + all[i].Gustos + " " + all[i].Notas,
			)
			if !strings.Contains(haystack, normQ) {
				continue
			}
		}
		out = append(out, all[i])
	}
	return out, nil
}

func (r *Repository) Update(ctx context.Context, c Client, replaceDates bool) (*Client, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciando transacción update client %d: %w", c.ID, err)
	}
	defer tx.Rollback()

	const query = `
		UPDATE clientes
		SET
			nombre     = ?1,
			telefono   = ?2,
			instagram  = ?3,
			direccion  = ?4,
			alergias   = ?5,
			gustos     = ?6,
			notas      = ?7,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?8`

	res, err := tx.ExecContext(ctx, query,
		c.Nombre, c.Telefono, c.Instagram, c.Direccion, c.Alergias, c.Gustos, c.Notas, c.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("actualizando cliente %d: %w", c.ID, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, ErrNotFound
	}

	if replaceDates {
		if err := replaceDatesTx(ctx, tx, c.ID, c.FechasEspeciales); err != nil {
			return nil, fmt.Errorf("actualizando fechas especiales del cliente %d: %w", c.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmando update client %d: %w", c.ID, err)
	}

	detail, err := r.GetByID(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	return &detail.Client, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM clientes WHERE id = ?1`, id)
	if err != nil {
		return fmt.Errorf("eliminando cliente %d: %w", id, err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}

type specialDateWithClient struct {
	FechaID         int64
	ClienteID       int64
	ClienteNombre   string
	ClienteTelefono string
	ClienteAlergias string
	ClienteGustos   string
	Etiqueta        string
	Tipo            DateType
	Mes             int
	Dia             int
	Anio            *int
	Notas           string
}

func (r *Repository) listAllSpecialDatesWithClients(ctx context.Context) ([]specialDateWithClient, error) {
	const query = `
		SELECT
			f.id, f.cliente_id, c.nombre, c.telefono, c.alergias, c.gustos,
			f.etiqueta, f.tipo, f.mes, f.dia, f.anio, f.notas
		FROM cliente_fechas f
		INNER JOIN clientes c ON c.id = f.cliente_id
		ORDER BY f.mes ASC, f.dia ASC, lower(c.nombre) ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("consultando fechas especiales: %w", err)
	}
	defer rows.Close()

	var out []specialDateWithClient
	for rows.Next() {
		var row specialDateWithClient
		var anio sql.NullInt64
		if err := rows.Scan(
			&row.FechaID,
			&row.ClienteID,
			&row.ClienteNombre,
			&row.ClienteTelefono,
			&row.ClienteAlergias,
			&row.ClienteGustos,
			&row.Etiqueta,
			&row.Tipo,
			&row.Mes,
			&row.Dia,
			&anio,
			&row.Notas,
		); err != nil {
			return nil, fmt.Errorf("escaneando fecha especial: %w", err)
		}
		if anio.Valid {
			v := int(anio.Int64)
			row.Anio = &v
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func replaceDatesTx(ctx context.Context, tx *sql.Tx, clientID int64, dates []SpecialDate) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM cliente_fechas WHERE cliente_id = ?1`, clientID); err != nil {
		return err
	}
	const ins = `
		INSERT INTO cliente_fechas (cliente_id, etiqueta, tipo, mes, dia, anio, notas)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7)`
	for _, d := range dates {
		if _, err := tx.ExecContext(ctx, ins, clientID, d.Etiqueta, d.Tipo, d.Mes, d.Dia, d.Anio, d.Notas); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) getDatesByClient(ctx context.Context, clientID int64) ([]SpecialDate, error) {
	const query = `
		SELECT id, cliente_id, etiqueta, tipo, mes, dia, anio, notas
		FROM cliente_fechas
		WHERE cliente_id = ?1
		ORDER BY mes ASC, dia ASC, id ASC`
	rows, err := r.db.QueryContext(ctx, query, clientID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo fechas del cliente %d: %w", clientID, err)
	}
	defer rows.Close()

	out := []SpecialDate{}
	for rows.Next() {
		var d SpecialDate
		var anio sql.NullInt64
		if err := rows.Scan(&d.ID, &d.ClienteID, &d.Etiqueta, &d.Tipo, &d.Mes, &d.Dia, &anio, &d.Notas); err != nil {
			return nil, err
		}
		if anio.Valid {
			v := int(anio.Int64)
			d.Anio = &v
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repository) getAllDatesGrouped(ctx context.Context) (map[int64][]SpecialDate, error) {
	const query = `
		SELECT id, cliente_id, etiqueta, tipo, mes, dia, anio, notas
		FROM cliente_fechas
		ORDER BY mes ASC, dia ASC, id ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("obteniendo todas las fechas especiales: %w", err)
	}
	defer rows.Close()

	grouped := make(map[int64][]SpecialDate)
	for rows.Next() {
		var d SpecialDate
		var anio sql.NullInt64
		if err := rows.Scan(&d.ID, &d.ClienteID, &d.Etiqueta, &d.Tipo, &d.Mes, &d.Dia, &anio, &d.Notas); err != nil {
			return nil, err
		}
		if anio.Valid {
			v := int(anio.Int64)
			d.Anio = &v
		}
		grouped[d.ClienteID] = append(grouped[d.ClienteID], d)
	}
	return grouped, rows.Err()
}

func (r *Repository) getOrderHistory(ctx context.Context, clientID int64) ([]ClientOrderSummary, error) {
	const query = `
		SELECT
			p.id,
			p.codigo,
			p.estado,
			p.fecha_entrega,
			p.total_cop,
			COALESCE((SELECT SUM(pg.monto_cop) FROM pedido_pagos pg WHERE pg.pedido_id = p.id), 0) AS pagado_cop,
			p.tematica,
			p.created_at
		FROM pedidos p
		WHERE p.cliente_id = ?1
		ORDER BY p.created_at DESC, p.id DESC`

	rows, err := r.db.QueryContext(ctx, query, clientID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo historial de pedidos del cliente %d: %w", clientID, err)
	}
	defer rows.Close()

	out := []ClientOrderSummary{}
	for rows.Next() {
		var item ClientOrderSummary
		var pagado float64
		var createdRaw string
		if err := rows.Scan(
			&item.ID,
			&item.Codigo,
			&item.Estado,
			&item.FechaEntrega,
			&item.TotalCOP,
			&pagado,
			&item.Tematica,
			&createdRaw,
		); err != nil {
			return nil, err
		}
		item.SaldoPendienteCOP = math.Max(0, math.Round(item.TotalCOP-pagado))
		if createdRaw != "" {
			if t, err := database.ParseTime(createdRaw); err == nil {
				item.CreatedAt = t
			}
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
