export type OrderStatus =
  | "cotizado"
  | "confirmado"
  | "en_produccion"
  | "listo"
  | "entregado"
  | "cancelado";

export type DeliveryType = "recoge" | "domicilio";
export type OrderItemType = "receta" | "libre";
export type PaymentMethod =
  | "efectivo"
  | "nequi"
  | "daviplata"
  | "transferencia"
  | "otro";
export type PaymentStatus = "pendiente" | "parcial" | "pagado";

export interface OrderItem {
  id?: number;
  pedido_id?: number;
  tipo: OrderItemType;
  receta_id?: number | null;
  nombre: string;
  factor: number;
  cantidad: number;
  unidad: string;
  costo_operativo_cop: number;
  precio_unitario_cop: number;
  subtotal_cop: number;
  ejecucion_id?: number | null;
  notas?: string;
}

export interface OrderPayment {
  id: number;
  pedido_id: number;
  monto_cop: number;
  metodo: PaymentMethod;
  referencia?: string;
  notas?: string;
  pagado_at: string;
}

export interface Order {
  id: number;
  codigo: string;
  cliente_id?: number | null;
  cliente_nombre: string;
  cliente_telefono?: string;
  estado: OrderStatus;
  fecha_entrega?: string;
  hora_entrega?: string;
  tipo_entrega: DeliveryType;
  direccion_entrega?: string;
  tematica?: string;
  dedicatoria?: string;
  imagen_referencia_url?: string;
  notas?: string;
  subtotal_cop: number;
  descuento_cop: number;
  total_cop: number;
  costo_estimado_cop: number;
  ganancia_estimada_cop: number;
  total_pagado_cop: number;
  saldo_pendiente_cop: number;
  estado_pago: PaymentStatus;
  items: OrderItem[];
  pagos: OrderPayment[];
  created_at: string;
  updated_at: string;
}

export interface SaveOrderInput {
  cliente_id?: number | null;
  clear_cliente_id?: boolean;
  cliente_nombre: string;
  cliente_telefono?: string;
  estado?: OrderStatus;
  fecha_entrega?: string;
  hora_entrega?: string;
  tipo_entrega?: DeliveryType;
  direccion_entrega?: string;
  tematica?: string;
  dedicatoria?: string;
  notas?: string;
  descuento_cop?: number;
  items: OrderItem[];
}

export interface AddPaymentInput {
  monto_cop: number;
  metodo: PaymentMethod;
  referencia?: string;
  notas?: string;
}

export interface PrefillOrderState {
  cliente_id?: number | null;
  cliente_nombre?: string;
  cliente_telefono?: string;
  direccion_entrega?: string;
  items: OrderItem[];
  notas?: string;
}
