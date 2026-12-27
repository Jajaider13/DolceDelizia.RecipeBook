import { formatCOP } from "../../lib/currency";
import type { Order, OrderItem, OrderStatus, PaymentMethod, PaymentStatus } from "./types";
import type { BadgeVariant } from "../../components";

export const orderStatusMeta: Record<
  OrderStatus,
  { label: string; variant: BadgeVariant }
> = {
  cotizado: { label: "Cotizado", variant: "subtle" },
  confirmado: { label: "Confirmado", variant: "brand" },
  en_produccion: { label: "En producción", variant: "sky" },
  listo: { label: "Listo", variant: "mint" },
  entregado: { label: "Entregado", variant: "success" },
  cancelado: { label: "Cancelado", variant: "danger" },
};

export const paymentStatusMeta: Record<
  PaymentStatus,
  { label: string; variant: BadgeVariant }
> = {
  pendiente: { label: "Pendiente", variant: "warning" },
  parcial: { label: "Abonado", variant: "info" },
  pagado: { label: "Pagado", variant: "success" },
};

export const paymentMethodLabels: Record<PaymentMethod, string> = {
  efectivo: "Efectivo",
  nequi: "Nequi",
  daviplata: "Daviplata",
  transferencia: "Transferencia",
  otro: "Otro",
};

export interface OrderDraftTotals {
  subtotal: number;
  total: number;
  costo: number;
  ganancia: number;
  margenPct: number;
}

export function computeOrderDraftTotals(
  items: OrderItem[],
  descuentoCOP: number,
): OrderDraftTotals {
  const subtotal = Math.round(
    items.reduce((acc, it) => acc + (it.subtotal_cop || 0), 0),
  );
  const costo = Math.round(
    items.reduce((acc, it) => acc + (it.costo_operativo_cop || 0), 0),
  );
  const descuento = Math.max(0, Math.round(descuentoCOP || 0));
  const total = Math.max(0, subtotal - descuento);
  const ganancia = total - costo;
  const margenPct =
    total > 0 ? Math.round((ganancia / total) * 1000) / 10 : 0;

  return { subtotal, total, costo, ganancia, margenPct };
}

export interface AgendaGroups {
  atrasados: Order[];
  hoy: Order[];
  manana: Order[];
  proximos7Dias: Order[];
  masAdelante: Order[];
  sinFecha: Order[];
}

function addDaysISO(isoDate: string, days: number): string {
  const [y, m, d] = isoDate.split("-").map(Number);
  const dt = new Date(Date.UTC(y, m - 1, d + days));
  return dt.toISOString().slice(0, 10);
}

export function getTodayISO(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, "0");
  const d = String(now.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

export function groupOrdersByAgenda(
  orders: Order[],
  todayISO: string = getTodayISO(),
): AgendaGroups {
  const tomorrow = addDaysISO(todayISO, 1);
  const plus7 = addDaysISO(todayISO, 7);

  const groups: AgendaGroups = {
    atrasados: [],
    hoy: [],
    manana: [],
    proximos7Dias: [],
    masAdelante: [],
    sinFecha: [],
  };

  for (const o of orders) {
    if (o.estado === "entregado" || o.estado === "cancelado") continue;
    const f = (o.fecha_entrega || "").trim();
    if (!f) {
      groups.sinFecha.push(o);
    } else if (f < todayISO) {
      groups.atrasados.push(o);
    } else if (f === todayISO) {
      groups.hoy.push(o);
    } else if (f === tomorrow) {
      groups.manana.push(o);
    } else if (f <= plus7) {
      groups.proximos7Dias.push(o);
    } else {
      groups.masAdelante.push(o);
    }
  }

  return groups;
}

export function buildOrderWhatsAppSummary(order: Order): string {
  const lines: string[] = [
    `Hola ${order.cliente_nombre}! Resumen de tu pedido *${order.codigo}* en *Dolce Delizia*:`,
    "",
  ];

  for (const it of order.items) {
    lines.push(
      `• ${it.nombre} (${it.cantidad} ${it.unidad}) — ${formatCOP(it.subtotal_cop)}`,
    );
  }

  if (order.fecha_entrega) {
    lines.push(
      "",
      `*Entrega:* ${order.fecha_entrega}${order.hora_entrega ? ` a las ${order.hora_entrega}` : ""} (${order.tipo_entrega === "domicilio" ? "Domicilio" : "Recoge en punto"})`,
    );
  }
  if (order.dedicatoria) {
    lines.push(`*Dedicatoria:* ${order.dedicatoria}`);
  }

  lines.push("", `*Total:* ${formatCOP(order.total_cop)} COP`);
  if (order.total_pagado_cop > 0) {
    lines.push(`*Abonado:* ${formatCOP(order.total_pagado_cop)} COP`);
  }
  if (order.saldo_pendiente_cop > 0) {
    lines.push(`*Saldo pendiente:* ${formatCOP(order.saldo_pendiente_cop)} COP`);
  } else {
    lines.push(`*Estado de pago:* Pagado en su totalidad`);
  }

  return lines.join("\n");
}
