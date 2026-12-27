import { formatCOP } from "../../lib/currency";
import type { OrderItem, PrefillOrderState } from "../orders/types";
import type { RecipeSubRecipe, SaveRecipeInput } from "../recipes/types";
import type { ExtraCostItem, ModularCostResult } from "./types";

export function buildSaveAsRecipePayload(
  name: string,
  yieldQty: number,
  yieldUnit: string,
  result: ModularCostResult,
  extras: ExtraCostItem[],
  tiempoArmadoExtraMin: number,
): SaveRecipeInput {
  const grouped = new Map<
    number,
    { cantidad: number; roles: string[] }
  >();

  for (const comp of result.componentes) {
    const existing = grouped.get(comp.receta_id);
    const roleLabel = comp.rol.trim();
    if (existing) {
      existing.cantidad = Number(
        (existing.cantidad + comp.rendimiento_esperado).toFixed(4),
      );
      if (roleLabel && !existing.roles.includes(roleLabel)) {
        existing.roles.push(roleLabel);
      }
    } else {
      grouped.set(comp.receta_id, {
        cantidad: Number(comp.rendimiento_esperado.toFixed(4)),
        roles: roleLabel ? [roleLabel] : [],
      });
    }
  }

  const subRecetas: RecipeSubRecipe[] = Array.from(grouped.entries()).map(
    ([subRecetaId, data]) => ({
      sub_receta_id: subRecetaId,
      cantidad: data.cantidad,
      notas: data.roles.join(" + "),
    }),
  );

  const cleanExtras = extras
    .filter((e) => e.nombre.trim() !== "" || e.monto > 0)
    .map((e) => ({
      nombre: e.nombre.trim() || "Extra",
      categoria: e.categoria,
      monto: e.monto,
      es_escalable: e.es_escalable,
      es_estimado: e.es_estimado,
      notas: e.notas?.trim() || undefined,
    }));

  const trimmedName = name.trim() || result.nombre || "Torta personalizada";
  const layerSummary = result.componentes
    .map((c) => `${c.rol || "Capa"}: ${c.nombre}`)
    .join(" · ");

  return {
    nombre: trimmedName,
    descripcion: layerSummary
      ? `Armada en Arma tu Torta (${layerSummary})`
      : "Armada en Arma tu Torta",
    clasificacion: "Compuesta",
    rendimiento_base: yieldQty > 0 ? yieldQty : 1,
    unidad_rendimiento: yieldUnit.trim() || "porciones",
    tiempo_activo_min: Math.max(0, tiempoArmadoExtraMin || 0),
    tiempo_horno_min: 0,
    sobreescribir_tiempo_subrecetas: false,
    ingredientes: [],
    sub_recetas: subRecetas,
    pasos: [
      {
        orden: 1,
        instruccion: `Armar y ensamblar las capas: ${layerSummary || trimmedName}.`,
      },
    ],
    costos_extra: cleanExtras,
  };
}

export function buildModularOrderPrefill(
  name: string,
  result: ModularCostResult,
  extras: ExtraCostItem[],
): PrefillOrderState {
  const finalPrice = Math.round(
    result.precio_fijado_eval?.precio_fijado ?? result.precio_sugerido,
  );
  const validExtras = extras.filter(
    (e) => e.nombre.trim() !== "" || e.monto > 0,
  );

  const extraItems: OrderItem[] = validExtras.map((e) => {
    const applied = Math.round(
      e.es_escalable ? e.monto * result.factor : e.monto,
    );
    return {
      tipo: "libre",
      nombre: e.nombre.trim() || "Extra",
      factor: 1,
      cantidad: 1,
      unidad: "ud",
      costo_operativo_cop: applied,
      precio_unitario_cop: applied,
      subtotal_cop: applied,
      notas: e.notas ?? "",
    };
  });

  const extrasTotal = extraItems.reduce((acc, i) => acc + i.subtotal_cop, 0);
  const layersPricePool = Math.max(0, finalPrice - extrasTotal);
  const layersCostPool = Math.max(
    0,
    Math.round(result.costo_operativo_total - extrasTotal),
  );

  const totalMP = result.componentes.reduce(
    (acc, c) => acc + Math.max(0, c.costo_materia_prima_cop),
    0,
  );
  const count = result.componentes.length;

  let assignedPrice = 0;
  let assignedCost = 0;

  const layerItems: OrderItem[] = result.componentes.map((comp, idx) => {
    const isLast = idx === count - 1;
    const weight =
      totalMP > 0
        ? Math.max(0, comp.costo_materia_prima_cop) / totalMP
        : 1 / Math.max(1, count);

    const subtotal = isLast
      ? Math.max(0, layersPricePool - assignedPrice)
      : Math.round(layersPricePool * weight);
    const cost = isLast
      ? Math.max(0, layersCostPool - assignedCost)
      : Math.round(layersCostPool * weight);

    assignedPrice += subtotal;
    assignedCost += cost;

    const qty = comp.rendimiento_esperado > 0 ? comp.rendimiento_esperado : 1;
    return {
      tipo: "receta",
      receta_id: comp.receta_id,
      nombre: comp.rol ? `${comp.rol}: ${comp.nombre}` : comp.nombre,
      factor: comp.factor_aplicado,
      cantidad: comp.rendimiento_esperado,
      unidad: comp.unidad_rendimiento,
      costo_operativo_cop: cost,
      precio_unitario_cop: Math.round(subtotal / qty),
      subtotal_cop: subtotal,
    };
  });

  const title = name.trim() || result.nombre || "Torta personalizada";
  return {
    items: [...layerItems, ...extraItems],
    notas: `Torta armada: ${title} (${formatCOP(finalPrice)} COP)`,
  };
}

export function buildModularWhatsAppText(
  name: string,
  result: ModularCostResult,
  panSummary: string,
  anticipoPct?: number,
): string {
  const finalPrice =
    result.precio_fijado_eval?.precio_fijado ?? result.precio_sugerido;
  const title = name.trim() || result.nombre || "Torta personalizada";
  const yieldLine = `${result.rendimiento_esperado} ${result.unidad_rendimiento}${
    panSummary ? ` (${panSummary})` : ""
  }`;

  const lines: string[] = [
    `Hola! Te comparto la cotización de *Dolce Delizia*:`,
    ``,
    `*Producto:* ${title}`,
    `*Tamaño:* ${yieldLine}`,
  ];

  if (result.componentes.length > 0) {
    lines.push(`*Composición:*`);
    for (const comp of result.componentes) {
      const role = comp.rol.trim() || "Capa";
      lines.push(`• ${role}: ${comp.nombre}`);
    }
  }

  if (result.extras && result.extras.length > 0) {
    const names = result.extras
      .filter((e) => e.nombre.trim() !== "")
      .map((e) => e.nombre.trim());
    if (names.length > 0) {
      lines.push(`*Incluye:* ${names.join(", ")}`);
    }
  }

  lines.push(`*Valor total:* ${formatCOP(finalPrice)} COP`);
  if (anticipoPct && anticipoPct > 0 && anticipoPct < 100) {
    const anticipo = Math.round((finalPrice * anticipoPct) / 100);
    lines.push(
      `*Reserva (${anticipoPct}%):* ${formatCOP(anticipo)} COP para confirmar tu pedido`,
    );
  }
  lines.push(``, `Quedo atenta para confirmar fecha y detalles.`);

  return lines.join("\n");
}
