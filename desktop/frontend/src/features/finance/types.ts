export type ExpenseCategory =
  | "insumos"
  | "empaques"
  | "servicios"
  | "publicidad"
  | "equipos"
  | "otros";

export interface Expense {
  id: number;
  fecha: string;
  concepto: string;
  categoria: ExpenseCategory;
  monto_cop: number;
  es_fijo: boolean;
  notas?: string;
  created_at: string;
}

export interface CreateExpenseInput {
  fecha: string;
  concepto: string;
  categoria: ExpenseCategory;
  monto_cop: number;
  es_fijo: boolean;
  notas?: string;
}

export interface CategoryTotal {
  categoria: ExpenseCategory;
  total_cop: number;
}

export interface BreakEvenSummary {
  gastos_fijos_objetivo_cop: number;
  fuente_gastos_fijos: "registrados" | "config_costos" | "sin_definir";
  margen_contribucion_pct: number;
  ticket_promedio_cop: number;
  ventas_equilibrio_cop: number;
  pedidos_equilibrio: number;
  progreso_pct: number;
  faltante_cop: number;
  alcanzado: boolean;
}

export interface GrowthFundSummary {
  crecimiento_pct: number;
  aportado_mes_cop: number;
  aportado_total_cop: number;
  invertido_equipos_total_cop: number;
  disponible_estimado_cop: number;
}

export interface MonthlyTrendPoint {
  month: string;
  ingresos_cobrados_cop: number;
  gastos_cop: number;
  flujo_neto_cop: number;
}

export interface MonthlySummary {
  month: string;
  moneda: string;
  ingresos_cobrados_cop: number;
  por_metodo: Record<string, number>;
  ventas_totales_cop: number;
  cantidad_pedidos: number;
  pedidos_entregados: number;
  saldo_por_cobrar_mes_cop: number;
  costo_estimado_pedidos_cop: number;
  ganancia_estimada_pedidos_cop: number;
  gastos_fijos_cop: number;
  gastos_variables_cop: number;
  gastos_totales_cop: number;
  gastos_por_categoria: CategoryTotal[];
  flujo_neto_caja_cop: number;
  punto_equilibrio: BreakEvenSummary;
  fondo_crecimiento: GrowthFundSummary;
  tendencia_6m: MonthlyTrendPoint[];
}
