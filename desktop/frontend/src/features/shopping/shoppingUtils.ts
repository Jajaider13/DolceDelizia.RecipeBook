import { formatCOP } from "../../lib/currency";
import type { ShoppingItem, ShoppingListResult } from "./types";

export interface ShoppingProgress {
  totalCount: number;
  boughtCount: number;
  pendingCount: number;
  totalBudgetCOP: number;
  remainingBudgetCOP: number;
}

export function computeShoppingProgress(
  items: ShoppingItem[],
  purchasedKeys: Set<string>,
): ShoppingProgress {
  let boughtCount = 0;
  let totalBudgetCOP = 0;
  let remainingBudgetCOP = 0;

  for (const it of items) {
    totalBudgetCOP += it.costo_estimado_cop || 0;
    if (purchasedKeys.has(it.key)) {
      boughtCount += 1;
    } else {
      remainingBudgetCOP += it.costo_estimado_cop || 0;
    }
  }

  return {
    totalCount: items.length,
    boughtCount,
    pendingCount: items.length - boughtCount,
    totalBudgetCOP: Math.round(totalBudgetCOP),
    remainingBudgetCOP: Math.round(remainingBudgetCOP),
  };
}

export function buildShoppingWhatsAppText(
  result: ShoppingListResult,
  purchasedKeys: Set<string>,
): string {
  const pending = result.items.filter((it) => !purchasedKeys.has(it.key));
  const lines: string[] = [`*Lista de Compras — Dolce Delizia*`, ""];

  if (result.pedidos_incluidos.length > 0) {
    lines.push(`Pedidos: ${result.pedidos_incluidos.join(", ")}`);
  }
  if (result.recetas_incluidas.length > 0) {
    lines.push(`Recetas: ${result.recetas_incluidas.join(", ")}`);
  }
  if (
    result.pedidos_incluidos.length > 0 ||
    result.recetas_incluidas.length > 0
  ) {
    lines.push("");
  }

  let estTotal = 0;
  for (const it of pending) {
    estTotal += it.costo_estimado_cop || 0;
    const qtyLabel =
      it.tiene_presentacion && it.paquetes_sugeridos && it.cantidad_compra_unit
        ? `${it.paquetes_sugeridos} × ${it.cantidad_compra_unit} ${it.unidad_compra || it.unidad_base}`
        : `${it.faltante} ${it.unidad_base}`;
    const pricePart =
      !it.sin_precio && it.costo_estimado_cop > 0
        ? ` (~${formatCOP(it.costo_estimado_cop)})`
        : "";
    const provPart = it.proveedor ? ` [${it.proveedor}]` : "";
    lines.push(`☐ ${it.nombre}: ${qtyLabel}${pricePart}${provPart}`);
  }

  lines.push("", `*Presupuesto estimado:* ${formatCOP(estTotal)} COP`);
  return lines.join("\n");
}
