import { describe, expect, it } from "vitest";
import {
  buildShoppingWhatsAppText,
  computeShoppingProgress,
} from "./shoppingUtils";
import type { ShoppingItem, ShoppingListResult } from "./types";

const sampleItems: ShoppingItem[] = [
  {
    key: "ing:1",
    ingrediente_id: 1,
    nombre: "Mantequilla",
    tipo: "materia_prima",
    proveedor: "Lácteos Sur",
    origenes: ["pedidos"],
    unidad_base: "g",
    requerido: 1500,
    en_despensa: 250,
    faltante: 1250,
    tiene_presentacion: true,
    paquetes_sugeridos: 3,
    cantidad_compra_unit: 500,
    unidad_compra: "g",
    cantidad_sugerida_compra: 1500,
    precio_paquete_cop: 18000,
    costo_estimado_cop: 54000,
    sin_precio: false,
  },
  {
    key: "ing:2",
    ingrediente_id: 2,
    nombre: "Cacao",
    tipo: "materia_prima",
    origenes: ["stock_bajo"],
    unidad_base: "g",
    requerido: 500,
    en_despensa: 100,
    faltante: 400,
    tiene_presentacion: false,
    costo_estimado_cop: 16000,
    sin_precio: false,
  },
];

describe("shoppingUtils", () => {
  it("calcula progreso y presupuesto restante descontando ítems ya comprados", () => {
    const progress = computeShoppingProgress(sampleItems, new Set(["ing:1"]));
    expect(progress.totalCount).toBe(2);
    expect(progress.boughtCount).toBe(1);
    expect(progress.pendingCount).toBe(1);
    expect(progress.totalBudgetCOP).toBe(70000);
    expect(progress.remainingBudgetCOP).toBe(16000);
  });

  it("genera texto de lista de compras para WhatsApp omitiendo los ya comprados", () => {
    const result: ShoppingListResult = {
      items: sampleItems,
      total_items: 2,
      presupuesto_estimado_cop: 70000,
      items_sin_precio: 0,
      pedidos_incluidos: ["PED-0001"],
      recetas_incluidas: [],
    };

    const text = buildShoppingWhatsAppText(result, new Set(["ing:2"]));
    expect(text).toContain("Mantequilla");
    expect(text).toContain("3 × 500 g");
    expect(text).toContain("$ 54.000");
    expect(text).not.toContain("Cacao");
  });
});
