export type PantryCategory =
  | "lacteos"
  | "reposteria"
  | "frutas"
  | "galletas"
  | "otros";

export interface PantryItem {
  id: number;
  ingrediente_id?: number;
  ingrediente_nombre?: string;
  nombre: string;
  categoria: PantryCategory;
  cantidad: number;
  unidad: string;
  punto_reorden: number;
  en_stock: boolean;
  stock_bajo: boolean;
  notas?: string;
  created_at: string;
  updated_at: string;
}

export interface CreatePantryInput {
  ingrediente_id?: number;
  nombre: string;
  categoria: PantryCategory;
  cantidad: number;
  unidad: string;
  punto_reorden: number;
  notas?: string;
}

export interface UpdatePantryInput {
  ingrediente_id?: number;
  clear_ingrediente_id?: boolean;
  nombre?: string;
  categoria?: PantryCategory;
  cantidad?: number;
  unidad?: string;
  punto_reorden?: number;
  notas?: string;
}
