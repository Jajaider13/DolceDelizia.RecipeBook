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
  ingredientes?: RecipeIngredient[];
  sub_recetas?: RecipeSubRecipe[];
  pasos?: RecipeStep[];
  created_at?: string;
}

export interface SaveRecipeInput {
  nombre: string;
  descripcion?: string;
  clasificacion: string;
  rendimiento_base: number;
  unidad_rendimiento: string;
  es_favorita?: boolean;
  ingredientes: RecipeIngredient[];
  sub_recetas: RecipeSubRecipe[];
  pasos: RecipeStep[];
}

export interface ScaleInput {
  target_yield?: number
  factor?: number
}

export interface ConsolidatedIngredient {
  ingrediente_id: number
  cantidad_total: number
  unidad: string
}

export interface ScaledSubRecipe {
  sub_receta_id: number
  nombre: string
  cantidad_objetivo: number
  factor: number
  ingredientes?: RecipeIngredient[]
  sub_recetas?: ScaledSubRecipe[]
}

export interface ScaledBreakdown {
  ingredientes?: RecipeIngredient[]
  sub_recetas?: ScaledSubRecipe[]
}

export interface ScaledRecipe {
  receta_id: number
  nombre: string
  factor: number
  rendimiento_esperado: number
  unidad_rendimiento: string
  ingredientes_consolidados: ConsolidatedIngredient[]
  desglose: ScaledBreakdown
  pasos?: RecipeStep[]
}
