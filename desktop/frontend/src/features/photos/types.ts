export interface Photo {
  id: number;
  titulo?: string;
  descripcion?: string;
  receta_id?: number;
  receta_nombre?: string;
  imagen_url: string;
  created_at: string;
}

export interface UpdatePhotoInput {
  titulo?: string;
  descripcion?: string;
  receta_id?: number;
  clear_receta_id?: boolean;
}
