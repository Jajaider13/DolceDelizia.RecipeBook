export type UpcomingStatus =
  | "idea"
  | "planificado"
  | "en_proceso"
  | "completado";

export interface UpcomingCreation {
  id: number;
  titulo: string;
  descripcion?: string;
  fecha_objetivo?: string;
  estado: UpcomingStatus;
  receta_id?: number;
  receta_nombre?: string;
  etiquetas: string[];
  created_at: string;
  updated_at: string;
}

export interface CreateUpcomingInput {
  titulo: string;
  descripcion?: string;
  fecha_objetivo?: string;
  estado?: UpcomingStatus;
  receta_id?: number;
  etiquetas?: string[];
}

export interface UpdateUpcomingInput {
  titulo?: string;
  descripcion?: string;
  fecha_objetivo?: string;
  estado?: UpcomingStatus;
  receta_id?: number;
  clear_receta_id?: boolean;
  etiquetas?: string[];
}
