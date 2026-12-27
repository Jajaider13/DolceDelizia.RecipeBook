export type SpecialDateType = "cumpleanos" | "aniversario" | "otro";

export interface SpecialDate {
  id?: number;
  cliente_id?: number;
  etiqueta: string;
  tipo: SpecialDateType;
  mes: number;
  dia: number;
  anio?: number | null;
  notas?: string;
}

export interface ClientOrderSummary {
  id: number;
  codigo: string;
  estado: string;
  fecha_entrega?: string;
  total_cop: number;
  saldo_pendiente_cop: number;
  tematica?: string;
  created_at: string;
}

export interface Client {
  id: number;
  nombre: string;
  telefono?: string;
  instagram?: string;
  direccion?: string;
  alergias?: string;
  gustos?: string;
  notas?: string;
  fechas_especiales: SpecialDate[];
  total_pedidos: number;
  total_comprado_cop: number;
  ultimo_pedido_fecha?: string;
  created_at: string;
  updated_at: string;
}

export interface ClientDetail extends Client {
  pedidos: ClientOrderSummary[];
}

export interface UpcomingReminder {
  fecha_id: number;
  cliente_id: number;
  cliente_nombre: string;
  cliente_telefono?: string;
  cliente_alergias?: string;
  cliente_gustos?: string;
  etiqueta: string;
  tipo: SpecialDateType;
  mes: number;
  dia: number;
  anio?: number | null;
  proxima_fecha: string;
  dias_restantes: number;
  anios_cumple?: number | null;
  notas?: string;
}

export interface SaveClientInput {
  nombre: string;
  telefono?: string;
  instagram?: string;
  direccion?: string;
  alergias?: string;
  gustos?: string;
  notas?: string;
  fechas_especiales: SpecialDate[];
}
