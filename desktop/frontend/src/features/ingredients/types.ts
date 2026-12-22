export type BaseUnit = "g" | "ml" | "ud";

export interface Ingredient {
  id: number;
  nombre: string;
  unidad_base: BaseUnit;
  created_at: string;
}

export interface CreateIngredientInput {
  nombre: string;
  unidad_base: BaseUnit;
}

export interface UpdateIngredientInput {
  nombre?: string;
  unidad_base?: BaseUnit;
}
