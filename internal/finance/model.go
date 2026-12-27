package finance

import "time"

type ExpenseCategory string

const (
	CatInsumos    ExpenseCategory = "insumos"
	CatEmpaques   ExpenseCategory = "empaques"
	CatServicios  ExpenseCategory = "servicios"
	CatPublicidad ExpenseCategory = "publicidad"
	CatEquipos    ExpenseCategory = "equipos"
	CatOtros      ExpenseCategory = "otros"
)

type Expense struct {
	ID        int64           `json:"id"`
	Fecha     string          `json:"fecha"`
	Concepto  string          `json:"concepto"`
	Categoria ExpenseCategory `json:"categoria"`
	MontoCOP  float64         `json:"monto_cop"`
	EsFijo    bool            `json:"es_fijo"`
	Notas     string          `json:"notas,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

type CreateExpenseInput struct {
	Fecha     string
	Concepto  string
	Categoria ExpenseCategory
	MontoCOP  float64
	EsFijo    bool
	Notas     string
}

type ListExpensesParams struct {
	Month     string
	Categoria string
	Limit     int
	Offset    int
}

type CategoryTotal struct {
	Categoria ExpenseCategory `json:"categoria"`
	TotalCOP  float64         `json:"total_cop"`
}

type BreakEvenSummary struct {
	GastosFijosObjetivoCOP float64 `json:"gastos_fijos_objetivo_cop"`
	FuenteGastosFijos      string  `json:"fuente_gastos_fijos"` // "registrados" | "config_costos" | "sin_definir"
	MargenContribucionPct  float64 `json:"margen_contribucion_pct"`
	TicketPromedioCOP      float64 `json:"ticket_promedio_cop"`
	VentasEquilibrioCOP    float64 `json:"ventas_equilibrio_cop"`
	PedidosEquilibrio      int     `json:"pedidos_equilibrio"`
	ProgresoPct            float64 `json:"progreso_pct"`
	FaltanteCOP            float64 `json:"faltante_cop"`
	Alcanzado              bool    `json:"alcanzado"`
}

type GrowthFundSummary struct {
	CrecimientoPct           float64 `json:"crecimiento_pct"`
	AportadoMesCOP           float64 `json:"aportado_mes_cop"`
	AportadoTotalCOP         float64 `json:"aportado_total_cop"`
	InvertidoEquiposTotalCOP float64 `json:"invertido_equipos_total_cop"`
	DisponibleEstimadoCOP    float64 `json:"disponible_estimado_cop"`
}

type MonthlyTrendPoint struct {
	Month               string  `json:"month"`
	IngresosCobradosCOP float64 `json:"ingresos_cobrados_cop"`
	GastosCOP           float64 `json:"gastos_cop"`
	FlujoNetoCOP        float64 `json:"flujo_neto_cop"`
}

type MonthlySummary struct {
	Month                     string              `json:"month"`
	Moneda                    string              `json:"moneda"`
	IngresosCobradosCOP       float64             `json:"ingresos_cobrados_cop"`
	PorMetodo                 map[string]float64  `json:"por_metodo"`
	VentasTotalesCOP          float64             `json:"ventas_totales_cop"`
	CantidadPedidos           int                 `json:"cantidad_pedidos"`
	PedidosEntregados         int                 `json:"pedidos_entregados"`
	SaldoPorCobrarMesCOP      float64             `json:"saldo_por_cobrar_mes_cop"`
	CostoEstimadoPedidosCOP   float64             `json:"costo_estimado_pedidos_cop"`
	GananciaEstimadaPedidosCOP float64            `json:"ganancia_estimada_pedidos_cop"`
	GastosFijosCOP            float64             `json:"gastos_fijos_cop"`
	GastosVariablesCOP        float64             `json:"gastos_variables_cop"`
	GastosTotalesCOP          float64             `json:"gastos_totales_cop"`
	GastosPorCategoria        []CategoryTotal     `json:"gastos_por_categoria"`
	FlujoNetoCajaCOP          float64             `json:"flujo_neto_caja_cop"`
	PuntoEquilibrio           BreakEvenSummary    `json:"punto_equilibrio"`
	FondoCrecimiento          GrowthFundSummary   `json:"fondo_crecimiento"`
	Tendencia6M               []MonthlyTrendPoint `json:"tendencia_6m"`
}
