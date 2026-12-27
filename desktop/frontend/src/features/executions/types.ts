import { ScaledRecipe } from "../recipes/types";

export type ExecutionStatus = "in_progress" | "completed" | "cancelled";

export type StockDeductionStatus =
  | "deducted"
  | "partial"
  | "not_found"
  | "incompatible_unit";

export interface StockDeduction {
  ingrediente_id: number;
  nombre: string;
  requerido: number;
  descontado: number;
  faltante?: number;
  unidad: string;
  estado: StockDeductionStatus;
  detalle?: string;
}

export interface CostSnapshot {
  moneda: string;
  costo_bruto: number;
  costo_operativo_total: number;
  costo_esperado_por_unidad: number;
  costo_real_por_unidad?: number;
  precio_sugerido: number;
  precio_fijado?: number;
  ganancia_esperada_cop: number;
  costo_incompleto: boolean;
  usa_estimados: boolean;
}

export interface Execution {
  id: number;
  receta_id: number;
  estado: ExecutionStatus;
  factor: number;
  rendimiento_esperado: number;
  unidad_rendimiento: string;
  rendimiento_real?: number;
  varianza_pct?: number;
  notas?: string;
  snapshot: ScaledRecipe;
  costo_snapshot?: CostSnapshot;
  stock_deductions?: StockDeduction[];
  started_at: string;
  completed_at?: string;
}

export interface StartExecutionInput {
  target_yield?: number;
  factor?: number;
  notas?: string;
}

export interface FinishExecutionInput {
  estado: "completed" | "cancelled";
  rendimiento_real?: number;
  notas?: string;
}
