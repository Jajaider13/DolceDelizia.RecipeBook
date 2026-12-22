export interface Note {
  id: number;
  titulo: string;
  contenido: string;
  etiqueta?: string;
  receta_id?: number;
  receta_nombre?: string;
  fijada: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateNoteInput {
  titulo: string;
  contenido?: string;
  etiqueta?: string;
  receta_id?: number;
  fijada?: boolean;
}

export interface UpdateNoteInput {
  titulo?: string;
  contenido?: string;
  etiqueta?: string;
  receta_id?: number;
  clear_receta_id?: boolean;
  fijada?: boolean;
}
