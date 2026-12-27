import { describe, expect, it } from "vitest";
import {
  buildOrderWhatsAppSummary,
  computeOrderDraftTotals,
  groupOrdersByAgenda,
} from "./orderUtils";
import type { Order, OrderItem } from "./types";

describe("orderUtils", () => {
  it("calcula subtotal, total, costo, ganancia y margen de un borrador multi-ítem", () => {
    const items: OrderItem[] = [
      {
        tipo: "receta",
        receta_id: 1,
        nombre: "Torta Chocolate",
        factor: 1,
        cantidad: 12,
        unidad: "porciones",
        costo_operativo_cop: 45000,
        precio_unitario_cop: 7500,
        subtotal_cop: 90000,
      },
      {
        tipo: "libre",
        nombre: "Domicilio",
        factor: 1,
        cantidad: 1,
        unidad: "ud",
        costo_operativo_cop: 10000,
        precio_unitario_cop: 10000,
        subtotal_cop: 10000,
      },
    ];

    const totals = computeOrderDraftTotals(items, 5000);
    expect(totals.subtotal).toBe(100000);
    expect(totals.total).toBe(95000);
    expect(totals.costo).toBe(55000);
    expect(totals.ganancia).toBe(40000);
    expect(totals.margenPct).toBeCloseTo(42.1, 1);
  });

  it("agrupa pedidos activos en secciones de agenda e ignora entregados y cancelados", () => {
    const makeOrder = (id: number, fecha: string, estado: Order["estado"] = "confirmado"): Order => ({
      id,
      codigo: `PED-000${id}`,
      cliente_nombre: `Cliente ${id}`,
      estado,
      fecha_entrega: fecha,
      tipo_entrega: "recoge",
      subtotal_cop: 50000,
      descuento_cop: 0,
      total_cop: 50000,
      costo_estimado_cop: 25000,
      ganancia_estimada_cop: 25000,
      total_pagado_cop: 0,
      saldo_pendiente_cop: 50000,
      estado_pago: "pendiente",
      items: [],
      pagos: [],
      created_at: "",
      updated_at: "",
    });

    const groups = groupOrdersByAgenda(
      [
        makeOrder(1, "2027-01-09"), // atrasado
        makeOrder(2, "2027-01-10"), // hoy
        makeOrder(3, "2027-01-11"), // mañana
        makeOrder(4, "2027-01-15"), // proximos7Dias
        makeOrder(5, "2027-02-01"), // masAdelante
        makeOrder(6, ""), // sinFecha
        makeOrder(7, "2027-01-10", "entregado"), // ignorado
        makeOrder(8, "2027-01-10", "cancelado"), // ignorado
      ],
      "2027-01-10",
    );

    expect(groups.atrasados.map((o) => o.id)).toEqual([1]);
    expect(groups.hoy.map((o) => o.id)).toEqual([2]);
    expect(groups.manana.map((o) => o.id)).toEqual([3]);
    expect(groups.proximos7Dias.map((o) => o.id)).toEqual([4]);
    expect(groups.masAdelante.map((o) => o.id)).toEqual([5]);
    expect(groups.sinFecha.map((o) => o.id)).toEqual([6]);
  });

  it("genera resumen de WhatsApp con total, abonado y saldo pendiente", () => {
    const text = buildOrderWhatsAppSummary({
      id: 1,
      codigo: "PED-0001",
      cliente_nombre: "Laura",
      estado: "confirmado",
      fecha_entrega: "2027-01-15",
      hora_entrega: "16:00",
      tipo_entrega: "recoge",
      subtotal_cop: 85000,
      descuento_cop: 0,
      total_cop: 85000,
      costo_estimado_cop: 40000,
      ganancia_estimada_cop: 45000,
      total_pagado_cop: 40000,
      saldo_pendiente_cop: 45000,
      estado_pago: "parcial",
      items: [
        {
          tipo: "receta",
          nombre: "Torta Chocolate",
          factor: 1,
          cantidad: 10,
          unidad: "porciones",
          costo_operativo_cop: 40000,
          precio_unitario_cop: 8500,
          subtotal_cop: 85000,
        },
      ],
      pagos: [],
      created_at: "",
      updated_at: "",
    });

    expect(text).toContain("PED-0001");
    expect(text).toContain("$ 85.000");
    expect(text).toContain("$ 45.000");
  });
});
