package client

import "time"

type DateType string

const (
	DateTipoCumpleanos  DateType = "cumpleanos"
	DateTipoAniversario DateType = "aniversario"
	DateTipoOtro        DateType = "otro"
)

type SpecialDate struct {
	ID        int64    `json:"id,omitempty"`
	ClienteID int64    `json:"cliente_id,omitempty"`
	Etiqueta  string   `json:"etiqueta"`
	Tipo      DateType `json:"tipo"`
	Mes       int      `json:"mes"`
	Dia       int      `json:"dia"`
	Anio      *int     `json:"anio,omitempty"`
	Notas     string   `json:"notas,omitempty"`
}

type ClientOrderSummary struct {
	ID                int64     `json:"id"`
	Codigo            string    `json:"codigo"`
	Estado            string    `json:"estado"`
	FechaEntrega      string    `json:"fecha_entrega,omitempty"`
	TotalCOP          float64   `json:"total_cop"`
	SaldoPendienteCOP float64   `json:"saldo_pendiente_cop"`
	Tematica          string    `json:"tematica,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type Client struct {
	ID                int64         `json:"id"`
	Nombre            string        `json:"nombre"`
	Telefono          string        `json:"telefono,omitempty"`
	Instagram         string        `json:"instagram,omitempty"`
	Direccion         string        `json:"direccion,omitempty"`
	Alergias          string        `json:"alergias,omitempty"`
	Gustos            string        `json:"gustos,omitempty"`
	Notas             string        `json:"notas,omitempty"`
	FechasEspeciales  []SpecialDate `json:"fechas_especiales"`
	TotalPedidos      int           `json:"total_pedidos"`
	TotalCompradoCOP  float64       `json:"total_comprado_cop"`
	UltimoPedidoFecha string        `json:"ultimo_pedido_fecha,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type ClientDetail struct {
	Client
	Pedidos []ClientOrderSummary `json:"pedidos"`
}

type UpcomingReminder struct {
	FechaID         int64    `json:"fecha_id"`
	ClienteID       int64    `json:"cliente_id"`
	ClienteNombre   string   `json:"cliente_nombre"`
	ClienteTelefono string   `json:"cliente_telefono,omitempty"`
	ClienteAlergias string   `json:"cliente_alergias,omitempty"`
	ClienteGustos   string   `json:"cliente_gustos,omitempty"`
	Etiqueta        string   `json:"etiqueta"`
	Tipo            DateType `json:"tipo"`
	Mes             int      `json:"mes"`
	Dia             int      `json:"dia"`
	Anio            *int     `json:"anio,omitempty"`
	ProximaFecha    string   `json:"proxima_fecha"`
	DiasRestantes   int      `json:"dias_restantes"`
	AniosCumple     *int     `json:"anios_cumple,omitempty"`
	Notas           string   `json:"notas,omitempty"`
}

type CreateInput struct {
	Nombre           string
	Telefono         string
	Instagram        string
	Direccion        string
	Alergias         string
	Gustos           string
	Notas            string
	FechasEspeciales []SpecialDate
}

type UpdateInput struct {
	Nombre           *string
	Telefono         *string
	Instagram        *string
	Direccion        *string
	Alergias         *string
	Gustos           *string
	Notas            *string
	FechasEspeciales *[]SpecialDate
}

type ListParams struct {
	Query             string
	OnlyWithAllergies bool
}
