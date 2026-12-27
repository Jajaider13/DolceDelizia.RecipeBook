import type { ExtraCostItem } from "../costing/types";

export interface RecipeIngredient {
  ingrediente_id: number;
  cantidad: number;
  unidad: string;
  notas?: string;
}

export interface RecipeSubRecipe {
  sub_receta_id: number;
  cantidad: number;
  notas?: string;
}

export interface RecipeStep {
  orden: number;
  instruccion: string;
}

export interface Recipe {
  id: number;
  nombre: string;
  descripcion?: string;
  clasificacion: string;
  rendimiento_base: number;
  unidad_rendimiento: string;
  imagen_url?: string;
  es_favorita?: boolean;
  tiempo_activo_min?: number;
  tiempo_horno_min?: number;
  sobreescribir_tiempo_subrecetas?: boolean;
  costo_estimado_rapido?: number;
  precio_venta_fijado?: number;
  margen_ganancia_pct?: number;
  crecimiento_pct?: number;
  comision_pct?: number;
  merma_cocina_pct?: number;
  servicios_pct?: number;
  molde_diametro_cm?: number | null;
  molde_alto_cm?: number | null;
  ingredientes?: RecipeIngredient[];
  sub_recetas?: RecipeSubRecipe[];
  pasos?: RecipeStep[];
  costos_extra?: ExtraCostItem[];
  created_at?: string;
}

export interface SaveRecipeInput {
  nombre: string;
  descripcion?: string;
  clasificacion: string;
  rendimiento_base: number;
  unidad_rendimiento: string;
  es_favorita?: boolean;
  tiempo_activo_min?: number;
  tiempo_horno_min?: number;
  sobreescribir_tiempo_subrecetas?: boolean;
  costo_estimado_rapido?: number | null;
  precio_venta_fijado?: number | null;
  margen_ganancia_pct?: number | null;
  crecimiento_pct?: number | null;
  comision_pct?: number | null;
  merma_cocina_pct?: number | null;
  servicios_pct?: number | null;
  molde_diametro_cm?: number | null;
  molde_alto_cm?: number | null;
  ingredientes: RecipeIngredient[];
  sub_recetas: RecipeSubRecipe[];
  pasos: RecipeStep[];
  costos_extra?: ExtraCostItem[];
}

export interface PatchRecipeInput {
  precio_venta_fijado?: number | null;
  costo_estimado_rapido?: number | null;
  margen_ganancia_pct?: number | null;
  crecimiento_pct?: number | null;
  comision_pct?: number | null;
  merma_cocina_pct?: number | null;
  servicios_pct?: number | null;
  molde_diametro_cm?: number | null;
  molde_alto_cm?: number | null;
}

export interface ScaleInput {
  target_yield?: number;
  factor?: number;
}

export interface ConsolidatedIngredient {
  ingrediente_id: number;
  cantidad_total: number;
  unidad: string;
}

export interface ScaledSubRecipe {
  sub_receta_id: number;
  nombre: string;
  cantidad_objetivo: number;
  factor: number;
  ingredientes?: RecipeIngredient[];
  sub_recetas?: ScaledSubRecipe[];
}

export interface ScaledBreakdown {
  ingredientes?: RecipeIngredient[];
  sub_recetas?: ScaledSubRecipe[];
}

export interface ScaledRecipe {
  receta_id: number;
  nombre: string;
  factor: number;
  rendimiento_esperado: number;
  unidad_rendimiento: string;
  tiempo_activo_total_min?: number;
  tiempo_horno_total_min?: number;
  tiempos_desde_subrecetas?: boolean;
  ingredientes_consolidados: ConsolidatedIngredient[];
  desglose: ScaledBreakdown;
  pasos?: RecipeStep[];
}
