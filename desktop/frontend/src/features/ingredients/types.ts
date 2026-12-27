export type BaseUnit = "g" | "ml" | "ud";
export type IngredientType = "materia_prima" | "empaque";

export interface Ingredient {
  id: number;
  nombre: string;
  unidad_base: BaseUnit;
  tipo: IngredientType;
  precio_compra: number;
  cantidad_compra: number;
  unidad_compra: string;
  merma_pct: number;
  costo_unitario_estimado: number;
  costo_por_unidad_base: number;
  tiene_precio: boolean;
  precio_es_estimado: boolean;
  proveedor?: string;
  precio_updated_at?: string;
  created_at: string;
}

export interface PriceHistoryEntry {
  id: number;
  ingrediente_id: number;
  precio_compra: number;
  cantidad_compra: number;
  unidad_compra: string;
  merma_pct: number;
  costo_por_unidad_base: number;
  es_estimado: boolean;
  proveedor?: string;
  notas?: string;
  variacion_pct?: number;
  registrado_at: string;
}

export interface CreateIngredientInput {
  nombre: string;
  unidad_base: BaseUnit;
  tipo?: IngredientType;
  precio_compra?: number;
  cantidad_compra?: number;
  unidad_compra?: string;
  merma_pct?: number;
  costo_unitario_estimado?: number;
  proveedor?: string;
  precio_notas?: string;
}

export interface UpdateIngredientInput {
  nombre?: string;
  unidad_base?: BaseUnit;
  tipo?: IngredientType;
  precio_compra?: number;
  cantidad_compra?: number;
  unidad_compra?: string;
  merma_pct?: number;
  costo_unitario_estimado?: number;
  proveedor?: string;
  precio_notas?: string;
}
