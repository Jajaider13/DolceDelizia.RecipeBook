import type { Ingredient } from "../ingredients/types";
import type { PantryItem } from "../pantry/types";

export interface RecipeTarget {
  receta_id: number;
  factor?: number;
  target_yield?: number;
}

export interface GenerateShoppingInput {
  order_ids?: number[];
  recipes?: RecipeTarget[];
  include_low_stock: boolean;
}

export interface ShoppingItem {
  key: string;
  ingrediente_id?: number;
  pantry_item_id?: number;
  nombre: string;
  tipo: string;
  proveedor?: string;
  origenes: string[];
  unidad_base: string;
  requerido: number;
  en_despensa: number;
  faltante: number;
  tiene_presentacion: boolean;
  paquetes_sugeridos?: number;
  cantidad_compra_unit?: number;
  unidad_compra?: string;
  cantidad_sugerida_compra?: number;
  precio_paquete_cop?: number;
  costo_estimado_cop: number;
  sin_precio: boolean;
  nota_despensa?: string;
}

export interface ShoppingListResult {
  items: ShoppingItem[];
  total_items: number;
  presupuesto_estimado_cop: number;
  items_sin_precio: number;
  pedidos_incluidos: string[];
  recetas_incluidas: string[];
}

export interface PurchaseInput {
  ingrediente_id?: number;
  pantry_item_id?: number;
  nombre: string;
  cantidad_comprada: number;
  unidad: string;
  precio_total_cop?: number;
  actualizar_precio: boolean;
  paquetes_comprados?: number;
  proveedor?: string;
  notas?: string;
}

export interface PurchaseResult {
  pantry_item: PantryItem;
  ingredient?: Ingredient;
  price_updated: boolean;
}
