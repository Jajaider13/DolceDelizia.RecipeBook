export type TrendSourceType = "pinterest";

export interface TrendSource {
  id: number;
  nombre: string;
  tipo: TrendSourceType;
  url: string;
  feed_url?: string;
  categoria?: string;
  idioma?: string;
  activa: boolean;
  ultimo_sync_at?: string;
  ultimo_error?: string;
  items_ultimo_sync: number;
  total_items: number;
  created_at: string;
}

export interface TrendItem {
  id: number;
  fuente_id: number;
  fuente_nombre: string;
  fuente_tipo: TrendSourceType;
  fuente_url: string;
  url_origen: string;
  titulo: string;
  descripcion?: string;
  autor?: string;
  tipo_contenido: "articulo" | "video" | "pin";
  categoria: string;
  categoria_label: string;
  etiquetas: string[];
  imagen_url?: string;
  imagen_remota?: string;
  imagen_local: boolean;
  video_id?: string;
  ingredientes: string[];
  pasos: string[];
  tiempo_total_min?: number;
  porciones?: string;
  tiene_receta: boolean;
  guardado: boolean;
  descartado: boolean;
  publicado_at?: string;
  fetched_at: string;
}

export interface TrendCategoryCount {
  slug: string;
  label: string;
  total: number;
}

export interface TrendSyncResult {
  trigger: string;
  started_at: string;
  finished_at?: string;
  fuentes: number;
  fuentes_con_error: number;
  nuevos: number;
  imagenes_guardadas: number;
  recetas_extraidas: number;
  errores: string[];
}

export interface TrendStatus {
  running: boolean;
  auto_sync: boolean;
  interval_horas: number;
  last_sync_at?: string;
  next_sync_at?: string;
  last_result?: TrendSyncResult;
  total_items: number;
  guardados: number;
  con_receta: number;
  fuentes_activas: number;
  categorias: TrendCategoryCount[];
}

export interface CreateTrendSourceInput {
  nombre?: string;
  tipo: TrendSourceType;
  url: string;
  categoria?: string;
  idioma?: string;
}
