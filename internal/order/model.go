package order

import "time"

type Status string

const (
	StatusCotizado     Status = "cotizado"
	StatusConfirmado   Status = "confirmado"
	StatusEnProduccion Status = "en_produccion"
	StatusListo        Status = "listo"
	StatusEntregado    Status = "entregado"
	StatusCancelado    Status = "cancelado"
)

type DeliveryType string

const (
	DeliveryRecoge    DeliveryType = "recoge"
	DeliveryDomicilio DeliveryType = "domicilio"
)

type ItemType string

const (
	ItemTipoReceta ItemType = "receta"
	ItemTipoLibre  ItemType = "libre"
)

type PaymentMethod string

const (
	PaymentEfectivo      PaymentMethod = "efectivo"
	PaymentNequi         PaymentMethod = "nequi"
	PaymentDaviplata     PaymentMethod = "daviplata"
	PaymentTransferencia PaymentMethod = "transferencia"
	PaymentOtro          PaymentMethod = "otro"
)

type PaymentStatus string

const (
	PaymentStatusPendiente PaymentStatus = "pendiente"
	PaymentStatusParcial   PaymentStatus = "parcial"
	PaymentStatusPagado    PaymentStatus = "pagado"
)

type OrderItem struct {
	ID                int64    `json:"id,omitempty"`
	PedidoID          int64    `json:"pedido_id,omitempty"`
	Tipo              ItemType `json:"tipo"`
	RecetaID          *int64   `json:"receta_id,omitempty"`
	Nombre            string   `json:"nombre"`
	Factor            float64  `json:"factor"`
	Cantidad          float64  `json:"cantidad"`
	Unidad            string   `json:"unidad"`
	CostoOperativoCOP float64  `json:"costo_operativo_cop"`
	PrecioUnitarioCOP float64  `json:"precio_unitario_cop"`
	SubtotalCOP       float64  `json:"subtotal_cop"`
	EjecucionID       *int64   `json:"ejecucion_id,omitempty"`
	Notas             string   `json:"notas,omitempty"`
}

type OrderPayment struct {
	ID         int64         `json:"id"`
	PedidoID   int64         `json:"pedido_id"`
	MontoCOP   float64       `json:"monto_cop"`
	Metodo     PaymentMethod `json:"metodo"`
	Referencia string        `json:"referencia,omitempty"`
	Notas      string        `json:"notas,omitempty"`
	PagadoAt   time.Time     `json:"pagado_at"`
}

type Order struct {
	ID                   int64          `json:"id"`
	Codigo               string         `json:"codigo"`
	ClienteID            *int64         `json:"cliente_id,omitempty"`
	ClienteNombre        string         `json:"cliente_nombre"`
	ClienteTelefono      string         `json:"cliente_telefono,omitempty"`
	Estado               Status         `json:"estado"`
	FechaEntrega         string         `json:"fecha_entrega,omitempty"`
	HoraEntrega          string         `json:"hora_entrega,omitempty"`
	TipoEntrega          DeliveryType   `json:"tipo_entrega"`
	DireccionEntrega     string         `json:"direccion_entrega,omitempty"`
	Tematica             string         `json:"tematica,omitempty"`
	Dedicatoria          string         `json:"dedicatoria,omitempty"`
	ImagenReferenciaPath string         `json:"-"`
	ImagenReferenciaURL  string         `json:"imagen_referencia_url,omitempty"`
	Notas                string         `json:"notas,omitempty"`
	SubtotalCOP          float64        `json:"subtotal_cop"`
	DescuentoCOP         float64        `json:"descuento_cop"`
	TotalCOP             float64        `json:"total_cop"`
	CostoEstimadoCOP     float64        `json:"costo_estimado_cop"`
	GananciaEstimadaCOP  float64        `json:"ganancia_estimada_cop"`
	TotalPagadoCOP       float64        `json:"total_pagado_cop"`
	SaldoPendienteCOP    float64        `json:"saldo_pendiente_cop"`
	EstadoPago           PaymentStatus  `json:"estado_pago"`
	Items                []OrderItem    `json:"items"`
	Pagos                []OrderPayment `json:"pagos"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}

type CreateInput struct {
	ClienteID        *int64
	ClienteNombre    string
	ClienteTelefono  string
	Estado           Status
	FechaEntrega     string
	HoraEntrega      string
	TipoEntrega      DeliveryType
	DireccionEntrega string
	Tematica         string
	Dedicatoria      string
	Notas            string
	DescuentoCOP     float64
	Items            []OrderItem
}

type UpdateInput struct {
	ClienteID        *int64
	ClearClienteID   bool
	ClienteNombre    *string
	ClienteTelefono  *string
	Estado           *Status
	FechaEntrega     *string
	HoraEntrega      *string
	TipoEntrega      *DeliveryType
	DireccionEntrega *string
	Tematica         *string
	Dedicatoria      *string
	Notas            *string
	DescuentoCOP     *float64
	Items            *[]OrderItem
}

type AddPaymentInput struct {
	MontoCOP   float64
	Metodo     PaymentMethod
	Referencia string
	Notas      string
}

type ListParams struct {
	Estado    string
	ClienteID int64
	FromDate  string
	ToDate   string
	Query    string
	Limit    int
	Offset   int
}
