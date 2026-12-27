export type ServiceMode = "porcentaje" | "detallado";
export type MarginStatus =
  | "saludable"
  | "atencion"
  | "alerta"
  | "perdida"
  | "incompleto";

export type ExtraCostCategory = "empaque" | "decoracion" | "domicilio" | "otro";

export interface CostConfig {
  configurado: boolean;
  moneda: string;
  tarifa_hora_trabajo: number;
  modo_servicios: ServiceMode;
  servicios_pct: number;
  costo_hora_horno: number;
  gastos_fijos_mensuales: number;
  horas_productivas_mes: number;
  merma_cocina_pct: number;
  crecimiento_pct: number;
  margen_ganancia_pct: number;
  margen_minimo_alerta_pct: number;
  comision_pct: number;
  redondeo_cop: number;
  updated_at?: string;
}

export interface ExtraCostItem {
  id?: number;
  nombre: string;
  categoria: ExtraCostCategory;
  monto: number;
  es_escalable: boolean;
  es_estimado: boolean;
  notas?: string;
}

export interface CalculateCostInput {
  target_yield?: number;
  factor?: number;
  margen_ganancia_pct?: number;
  crecimiento_pct?: number;
  comision_pct?: number;
  merma_cocina_pct?: number;
  servicios_pct?: number;
  modo_servicios?: ServiceMode;
  tarifa_hora_trabajo?: number;
  tiempo_activo_min?: number;
  tiempo_horno_min?: number;
  precio_venta_simulado?: number;
  usar_costo_estimado_receta?: boolean;
  costo_estimado_receta_override?: number;
  redondeo_cop?: number;
  extras_puntuales?: ExtraCostItem[];
}

export interface MissingIngredientPrice {
  ingrediente_id: number;
  nombre: string;
  unidad_base: string;
  motivo: string;
}

export interface IngredientCostLine {
  ingrediente_id: number;
  nombre: string;
  tipo: string;
  cantidad: number;
  unidad: string;
  costo_unitario_base: number;
  unidad_base: string;
  subtotal_cop: number;
  tiene_precio: boolean;
  es_estimado: boolean;
  error_unidad?: boolean;
}

export interface ExtraCostLine {
  origen: "receta" | "puntual";
  nombre: string;
  categoria: string;
  monto_base: number;
  monto_aplicado_cop: number;
  es_escalable: boolean;
  es_estimado: boolean;
  notas?: string;
}

export interface EffectiveParams {
  modo_servicios: ServiceMode;
  tarifa_hora_trabajo: number;
  servicios_pct: number;
  costo_hora_horno: number;
  gastos_fijos_mensuales: number;
  horas_productivas_mes: number;
  merma_cocina_pct: number;
  crecimiento_pct: number;
  margen_ganancia_pct: number;
  margen_minimo_alerta_pct: number;
  comision_pct: number;
  redondeo_cop: number;
}

export interface BreakdownItem {
  clave: string;
  etiqueta: string;
  monto_cop: number;
  pct_del_precio: number;
  explicacion: string;
  tono: string;
}

export interface FixedPriceEval {
  precio_fijado: number;
  precio_por_unidad: number;
  diferencia_vs_sugerido: number;
  fondo_crecimiento_cop: number;
  comision_cop: number;
  ganancia_real_cop: number;
  ganancia_real_por_unidad: number;
  margen_real_pct: number;
  estado_margen: MarginStatus;
  es_simulado: boolean;
  desglose: BreakdownItem[];
}

export interface CostResult {
  receta_id: number;
  nombre: string;
  factor: number;
  rendimiento_esperado: number;
  unidad_rendimiento: string;
  moneda: string;
  configurado: boolean;
  costo_incompleto: boolean;
  usa_estimados: boolean;
  usa_costo_estimado_receta: boolean;
  ingredientes_sin_precio?: MissingIngredientPrice[];
  alertas?: string[];
  ingredientes?: IngredientCostLine[];
  extras?: ExtraCostLine[];
  tiempo_activo_min: number;
  tiempo_horno_min: number;
  tiempo_incluye_subrecetas: boolean;
  parametros_aplicados: EffectiveParams;
  costo_materia_prima: number;
  costo_extras: number;
  costo_bruto: number;
  costo_bruto_por_unidad: number;
  costo_merma_cocina: number;
  costo_mano_obra: number;
  costo_servicios: number;
  costo_operativo_total: number;
  costo_por_unidad: number;
  precio_base_sin_redondeo: number;
  precio_sugerido: number;
  precio_sugerido_por_unidad: number;
  ajuste_redondeo: number;
  fondo_crecimiento_cop: number;
  comision_cop: number;
  ganancia_sugerida_cop: number;
  ganancia_sugerida_por_unidad: number;
  margen_ganancia_efectivo_pct: number;
  desglose_precio_sugerido: BreakdownItem[];
  precio_fijado_eval?: FixedPriceEval;
  estado_margen: MarginStatus;
}

export interface OverviewStats {
  total_recetas: number;
  recetas_costeadas: number;
  recetas_incompletas: number;
  recetas_en_alerta: number;
  margen_promedio_pct: number;
  ingredientes_sin_precio_count: number;
}

export interface RecipeCostSummary {
  receta_id: number;
  nombre: string;
  clasificacion: string;
  rendimiento_base: number;
  unidad_rendimiento: string;
  costo_bruto: number;
  costo_operativo_total: number;
  precio_sugerido: number;
  precio_fijado?: number;
  ganancia_cop: number;
  margen_pct: number;
  estado_margen: MarginStatus;
  costo_incompleto: boolean;
  usa_estimados: boolean;
  ingredientes_sin_precio_count: number;
  tiene_overrides: boolean;
}

export interface OverviewResponse {
  configurado: boolean;
  config: CostConfig;
  resumen: OverviewStats;
  recetas: RecipeCostSummary[];
}

export interface ModularComponentInput {
  rol: string;
  receta_id: number;
  factor?: number;
  target_yield?: number;
}

export interface ModularCalculateInput {
  nombre: string;
  rendimiento_objetivo: number;
  unidad_rendimiento: string;
  factor_global?: number;
  componentes: ModularComponentInput[];
  tiempo_armado_extra_min?: number;
  extras_puntuales?: ExtraCostItem[];
  margen_ganancia_pct?: number;
  crecimiento_pct?: number;
  comision_pct?: number;
  merma_cocina_pct?: number;
  servicios_pct?: number;
  modo_servicios?: ServiceMode;
  tarifa_hora_trabajo?: number;
  precio_venta_simulado?: number;
  redondeo_cop?: number;
}

export interface ModularComponentSummary {
  rol: string;
  receta_id: number;
  nombre: string;
  factor_aplicado: number;
  rendimiento_esperado: number;
  unidad_rendimiento: string;
  costo_materia_prima_cop: number;
  tiempo_activo_min: number;
  tiempo_horno_min: number;
}

export interface ModularCostResult extends CostResult {
  componentes: ModularComponentSummary[];
  tiempo_armado_extra_min: number;
}
