package costing

const (
	ModoServiciosPorcentaje = "porcentaje"
	ModoServiciosDetallado  = "detallado"

	EstadoSaludable  = "saludable"
	EstadoAtencion   = "atencion"
	EstadoAlerta     = "alerta"
	EstadoPerdida    = "perdida"
	EstadoIncompleto = "incompleto"
)

type Config struct {
	Configurado           bool    `json:"configurado"`
	Moneda                string  `json:"moneda"`
	TarifaHoraTrabajo     float64 `json:"tarifa_hora_trabajo"`
	ModoServicios         string  `json:"modo_servicios"`
	ServiciosPct          float64 `json:"servicios_pct"`
	CostoHoraHorno        float64 `json:"costo_hora_horno"`
	GastosFijosMensuales  float64 `json:"gastos_fijos_mensuales"`
	HorasProductivasMes   float64 `json:"horas_productivas_mes"`
	MermaCocinaPct        float64 `json:"merma_cocina_pct"`
	CrecimientoPct        float64 `json:"crecimiento_pct"`
	MargenGananciaPct     float64 `json:"margen_ganancia_pct"`
	MargenMinimoAlertaPct float64 `json:"margen_minimo_alerta_pct"`
	ComisionPct           float64 `json:"comision_pct"`
	RedondeoCOP           int     `json:"redondeo_cop"`
	UpdatedAt             string  `json:"updated_at,omitempty"`
}

func DefaultZeroConfig() Config {
	return Config{
		Configurado:   false,
		Moneda:        "COP",
		ModoServicios: ModoServiciosPorcentaje,
		RedondeoCOP:   0,
	}
}

type ExtraCostItem struct {
	Nombre      string  `json:"nombre"`
	Categoria   string  `json:"categoria"`
	Monto       float64 `json:"monto"`
	EsEscalable bool    `json:"es_escalable"`
	EsEstimado  bool    `json:"es_estimado"`
	Notas       string  `json:"notas,omitempty"`
}

type CalculateInput struct {
	TargetYield                *float64        `json:"target_yield,omitempty"`
	Factor                     *float64        `json:"factor,omitempty"`
	MargenGananciaPct          *float64        `json:"margen_ganancia_pct,omitempty"`
	CrecimientoPct             *float64        `json:"crecimiento_pct,omitempty"`
	ComisionPct                *float64        `json:"comision_pct,omitempty"`
	MermaCocinaPct             *float64        `json:"merma_cocina_pct,omitempty"`
	ServiciosPct               *float64        `json:"servicios_pct,omitempty"`
	ModoServicios              *string         `json:"modo_servicios,omitempty"`
	TarifaHoraTrabajo          *float64        `json:"tarifa_hora_trabajo,omitempty"`
	TiempoActivoMin            *float64        `json:"tiempo_activo_min,omitempty"`
	TiempoHornoMin             *float64        `json:"tiempo_horno_min,omitempty"`
	PrecioVentaSimulado        *float64        `json:"precio_venta_simulado,omitempty"`
	UsarCostoEstimadoReceta    *bool           `json:"usar_costo_estimado_receta,omitempty"`
	CostoEstimadoRecetaOverride *float64       `json:"costo_estimado_receta_override,omitempty"`
	RedondeoCOP                *int            `json:"redondeo_cop,omitempty"`
	ExtrasPuntuales            []ExtraCostItem `json:"extras_puntuales,omitempty"`
}

type MissingIngredientPrice struct {
	IngredienteID int64  `json:"ingrediente_id"`
	Nombre        string `json:"nombre"`
	UnidadBase    string `json:"unidad_base"`
	Motivo        string `json:"motivo"`
}

type IngredientCostLine struct {
	IngredienteID     int64   `json:"ingrediente_id"`
	Nombre            string  `json:"nombre"`
	Tipo              string  `json:"tipo"`
	Cantidad          float64 `json:"cantidad"`
	Unidad            string  `json:"unidad"`
	CostoUnitarioBase float64 `json:"costo_unitario_base"`
	UnidadBase        string  `json:"unidad_base"`
	SubtotalCOP       float64 `json:"subtotal_cop"`
	TienePrecio       bool    `json:"tiene_precio"`
	EsEstimado        bool    `json:"es_estimado"`
	ErrorUnidad       bool    `json:"error_unidad,omitempty"`
}

type ExtraCostLine struct {
	Origen           string  `json:"origen"` // "receta" | "puntual"
	Nombre           string  `json:"nombre"`
	Categoria        string  `json:"categoria"`
	MontoBase        float64 `json:"monto_base"`
	MontoAplicadoCOP float64 `json:"monto_aplicado_cop"`
	EsEscalable      bool    `json:"es_escalable"`
	EsEstimado       bool    `json:"es_estimado"`
	Notas            string  `json:"notas,omitempty"`
}

type EffectiveParams struct {
	ModoServicios         string  `json:"modo_servicios"`
	TarifaHoraTrabajo     float64 `json:"tarifa_hora_trabajo"`
	ServiciosPct          float64 `json:"servicios_pct"`
	CostoHoraHorno        float64 `json:"costo_hora_horno"`
	GastosFijosMensuales  float64 `json:"gastos_fijos_mensuales"`
	HorasProductivasMes   float64 `json:"horas_productivas_mes"`
	MermaCocinaPct        float64 `json:"merma_cocina_pct"`
	CrecimientoPct        float64 `json:"crecimiento_pct"`
	MargenGananciaPct     float64 `json:"margen_ganancia_pct"`
	MargenMinimoAlertaPct float64 `json:"margen_minimo_alerta_pct"`
	ComisionPct           float64 `json:"comision_pct"`
	RedondeoCOP           int     `json:"redondeo_cop"`
}

type BreakdownItem struct {
	Clave        string  `json:"clave"`
	Etiqueta     string  `json:"etiqueta"`
	MontoCOP     float64 `json:"monto_cop"`
	PctDelPrecio float64 `json:"pct_del_precio"`
	Explicacion  string  `json:"explicacion"`
	Tono         string  `json:"tono"`
}

type FixedPriceEval struct {
	PrecioFijado          float64         `json:"precio_fijado"`
	PrecioPorUnidad       float64         `json:"precio_por_unidad"`
	DiferenciaVsSugerido  float64         `json:"diferencia_vs_sugerido"`
	FondoCrecimientoCOP   float64         `json:"fondo_crecimiento_cop"`
	ComisionCOP           float64         `json:"comision_cop"`
	GananciaRealCOP       float64         `json:"ganancia_real_cop"`
	GananciaRealPorUnidad float64         `json:"ganancia_real_por_unidad"`
	MargenRealPct         float64         `json:"margen_real_pct"`
	EstadoMargen          string          `json:"estado_margen"`
	EsSimulado            bool            `json:"es_simulado"`
	Desglose              []BreakdownItem `json:"desglose"`
}

type CostResult struct {
	RecetaID                  int64                    `json:"receta_id"`
	Nombre                    string                   `json:"nombre"`
	Factor                    float64                  `json:"factor"`
	RendimientoEsperado       float64                  `json:"rendimiento_esperado"`
	UnidadRendimiento         string                   `json:"unidad_rendimiento"`
	Moneda                    string                   `json:"moneda"`
	Configurado               bool                     `json:"configurado"`
	CostoIncompleto           bool                     `json:"costo_incompleto"`
	UsaEstimados              bool                     `json:"usa_estimados"`
	UsaCostoEstimadoReceta    bool                     `json:"usa_costo_estimado_receta"`
	IngredientesSinPrecio     []MissingIngredientPrice `json:"ingredientes_sin_precio,omitempty"`
	Alertas                   []string                 `json:"alertas,omitempty"`
	Ingredientes              []IngredientCostLine     `json:"ingredientes,omitempty"`
	Extras                    []ExtraCostLine          `json:"extras,omitempty"`
	TiempoActivoMin           float64                  `json:"tiempo_activo_min"`
	TiempoHornoMin            float64                  `json:"tiempo_horno_min"`
	TiempoIncluyeSubrecetas   bool                     `json:"tiempo_incluye_subrecetas"`
	ParametrosAplicados       EffectiveParams          `json:"parametros_aplicados"`
	CostoMateriaPrima         float64                  `json:"costo_materia_prima"`
	CostoExtras               float64                  `json:"costo_extras"`
	CostoBruto                float64                  `json:"costo_bruto"`
	CostoBrutoPorUnidad       float64                  `json:"costo_bruto_por_unidad"`
	CostoMermaCocina          float64                  `json:"costo_merma_cocina"`
	CostoManoObra             float64                  `json:"costo_mano_obra"`
	CostoServicios            float64                  `json:"costo_servicios"`
	CostoOperativoTotal       float64                  `json:"costo_operativo_total"`
	CostoPorUnidad            float64                  `json:"costo_por_unidad"`
	PrecioBaseSinRedondeo     float64                  `json:"precio_base_sin_redondeo"`
	PrecioSugerido            float64                  `json:"precio_sugerido"`
	PrecioSugeridoPorUnidad   float64                  `json:"precio_sugerido_por_unidad"`
	AjusteRedondeo            float64                  `json:"ajuste_redondeo"`
	FondoCrecimientoCOP       float64                  `json:"fondo_crecimiento_cop"`
	ComisionCOP               float64                  `json:"comision_cop"`
	GananciaSugeridaCOP       float64                  `json:"ganancia_sugerida_cop"`
	GananciaSugeridaPorUnidad float64                  `json:"ganancia_sugerida_por_unidad"`
	MargenGananciaEfectivoPct float64                  `json:"margen_ganancia_efectivo_pct"`
	DesglosePrecioSugerido    []BreakdownItem          `json:"desglose_precio_sugerido"`
	PrecioFijadoEval          *FixedPriceEval          `json:"precio_fijado_eval,omitempty"`
	EstadoMargen              string                   `json:"estado_margen"`
}

type OverviewStats struct {
	TotalRecetas               int     `json:"total_recetas"`
	RecetasCosteadas           int     `json:"recetas_costeadas"`
	RecetasIncompletas         int     `json:"recetas_incompletas"`
	RecetasEnAlerta            int     `json:"recetas_en_alerta"`
	MargenPromedioPct          float64 `json:"margen_promedio_pct"`
	IngredientesSinPrecioCount int     `json:"ingredientes_sin_precio_count"`
}

type RecipeCostSummary struct {
	RecetaID                   int64    `json:"receta_id"`
	Nombre                     string   `json:"nombre"`
	Clasificacion              string   `json:"clasificacion"`
	RendimientoBase            float64  `json:"rendimiento_base"`
	UnidadRendimiento          string   `json:"unidad_rendimiento"`
	CostoBruto                 float64  `json:"costo_bruto"`
	CostoOperativoTotal        float64  `json:"costo_operativo_total"`
	PrecioSugerido             float64  `json:"precio_sugerido"`
	PrecioFijado               *float64 `json:"precio_fijado,omitempty"`
	GananciaCOP                float64  `json:"ganancia_cop"`
	MargenPct                  float64  `json:"margen_pct"`
	EstadoMargen               string   `json:"estado_margen"`
	CostoIncompleto            bool     `json:"costo_incompleto"`
	UsaEstimados               bool     `json:"usa_estimados"`
	IngredientesSinPrecioCount int      `json:"ingredientes_sin_precio_count"`
	TieneOverrides             bool     `json:"tiene_overrides"`
}

type OverviewResponse struct {
	Configurado bool                `json:"configurado"`
	Config      Config              `json:"config"`
	Resumen     OverviewStats       `json:"resumen"`
	Recetas     []RecipeCostSummary `json:"recetas"`
}

type ModularComponentInput struct {
	Rol         string   `json:"rol"`
	RecetaID    int64    `json:"receta_id"`
	Factor      *float64 `json:"factor,omitempty"`
	TargetYield *float64 `json:"target_yield,omitempty"`
}

type ModularCalculateInput struct {
	Nombre               string                  `json:"nombre"`
	RendimientoObjetivo  float64                 `json:"rendimiento_objetivo"`
	UnidadRendimiento    string                  `json:"unidad_rendimiento"`
	FactorGlobal         *float64                `json:"factor_global,omitempty"`
	Componentes          []ModularComponentInput `json:"componentes"`
	TiempoArmadoExtraMin float64                 `json:"tiempo_armado_extra_min"`
	ExtrasPuntuales      []ExtraCostItem         `json:"extras_puntuales,omitempty"`
	MargenGananciaPct    *float64                `json:"margen_ganancia_pct,omitempty"`
	CrecimientoPct       *float64                `json:"crecimiento_pct,omitempty"`
	ComisionPct          *float64                `json:"comision_pct,omitempty"`
	MermaCocinaPct       *float64                `json:"merma_cocina_pct,omitempty"`
	ServiciosPct         *float64                `json:"servicios_pct,omitempty"`
	ModoServicios        *string                 `json:"modo_servicios,omitempty"`
	TarifaHoraTrabajo    *float64                `json:"tarifa_hora_trabajo,omitempty"`
	PrecioVentaSimulado  *float64                `json:"precio_venta_simulado,omitempty"`
	RedondeoCOP          *int                    `json:"redondeo_cop,omitempty"`
}

type ModularComponentSummary struct {
	Rol                  string  `json:"rol"`
	RecetaID             int64   `json:"receta_id"`
	Nombre               string  `json:"nombre"`
	FactorAplicado       float64 `json:"factor_aplicado"`
	RendimientoEsperado  float64 `json:"rendimiento_esperado"`
	UnidadRendimiento    string  `json:"unidad_rendimiento"`
	CostoMateriaPrimaCOP float64 `json:"costo_materia_prima_cop"`
	TiempoActivoMin      float64 `json:"tiempo_activo_min"`
	TiempoHornoMin       float64 `json:"tiempo_horno_min"`
}

type ModularCostResult struct {
	CostResult
	Componentes          []ModularComponentSummary `json:"componentes"`
	TiempoArmadoExtraMin float64                   `json:"tiempo_armado_extra_min"`
}
