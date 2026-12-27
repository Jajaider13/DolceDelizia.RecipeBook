import { describe, expect, it } from "vitest";
import type { ExtraCostItem, ModularCostResult } from "./types";
import {
  buildModularOrderPrefill,
  buildModularWhatsAppText,
  buildSaveAsRecipePayload,
} from "./modularBuilderUtils";

function makeSampleModularResult(): ModularCostResult {
  return {
    receta_id: 0,
    nombre: "Torta Red Velvet + Queso Crema",
    factor: 1,
    rendimiento_esperado: 20,
    unidad_rendimiento: "porciones",
    moneda: "COP",
    configurado: true,
    costo_incompleto: false,
    usa_estimados: false,
    usa_costo_estimado_receta: false,
    tiempo_activo_min: 95,
    tiempo_horno_min: 40,
    tiempo_incluye_subrecetas: true,
    tiempo_armado_extra_min: 30,
    parametros_aplicados: {
      modo_servicios: "porcentaje",
      tarifa_hora_trabajo: 12000,
      servicios_pct: 8,
      costo_hora_horno: 0,
      gastos_fijos_mensuales: 0,
      horas_productivas_mes: 0,
      merma_cocina_pct: 5,
      crecimiento_pct: 10,
      margen_ganancia_pct: 35,
      margen_minimo_alerta_pct: 20,
      comision_pct: 0,
      redondeo_cop: 1000,
    },
    costo_materia_prima: 30000,
    costo_extras: 10000,
    costo_bruto: 40000,
    costo_bruto_por_unidad: 2000,
    costo_merma_cocina: 1500,
    costo_mano_obra: 19000,
    costo_servicios: 4840,
    costo_operativo_total: 65340,
    costo_por_unidad: 3267,
    precio_base_sin_redondeo: 118800,
    precio_sugerido: 119000,
    precio_sugerido_por_unidad: 5950,
    ajuste_redondeo: 200,
    fondo_crecimiento_cop: 11900,
    comision_cop: 0,
    ganancia_sugerida_cop: 41760,
    ganancia_sugerida_por_unidad: 2088,
    margen_ganancia_efectivo_pct: 35.09,
    desglose_precio_sugerido: [],
    estado_margen: "saludable",
    componentes: [
      {
        rol: "Bizcocho",
        receta_id: 1,
        nombre: "Bizcocho Red Velvet",
        factor_aplicado: 1,
        rendimiento_esperado: 10,
        unidad_rendimiento: "porciones",
        costo_materia_prima_cop: 18000,
        tiempo_activo_min: 25,
        tiempo_horno_min: 40,
      },
      {
        rol: "Relleno",
        receta_id: 2,
        nombre: "Crema de Queso",
        factor_aplicado: 1,
        rendimiento_esperado: 500,
        unidad_rendimiento: "g",
        costo_materia_prima_cop: 6000,
        tiempo_activo_min: 20,
        tiempo_horno_min: 0,
      },
      {
        rol: "Cobertura",
        receta_id: 2,
        nombre: "Crema de Queso",
        factor_aplicado: 0.5,
        rendimiento_esperado: 250,
        unidad_rendimiento: "g",
        costo_materia_prima_cop: 6000,
        tiempo_activo_min: 20,
        tiempo_horno_min: 0,
      },
    ],
  };
}

const sampleExtras: ExtraCostItem[] = [
  {
    nombre: "Caja alta con ventana",
    categoria: "empaque",
    monto: 6000,
    es_escalable: false,
    es_estimado: false,
  },
  {
    nombre: "Topper dorado",
    categoria: "decoracion",
    monto: 4000,
    es_escalable: false,
    es_estimado: true,
    notas: "Personalizado",
  },
];

describe("modularBuilderUtils", () => {
  it("consolidates duplicate sub_receta_id when building SaveRecipeInput", () => {
    const result = makeSampleModularResult();
    const payload = buildSaveAsRecipePayload(
      "Torta Red Velvet Especial",
      20,
      "porciones",
      result,
      sampleExtras,
      30,
    );

    expect(payload.nombre).toBe("Torta Red Velvet Especial");
    expect(payload.clasificacion).toBe("Compuesta");
    expect(payload.rendimiento_base).toBe(20);
    expect(payload.unidad_rendimiento).toBe("porciones");
    expect(payload.tiempo_activo_min).toBe(30);
    expect(payload.sobreescribir_tiempo_subrecetas).toBe(false);
    expect(payload.ingredientes).toEqual([]);
    expect(payload.sub_recetas).toHaveLength(2);

    const bizcocho = payload.sub_recetas.find((s) => s.sub_receta_id === 1);
    const crema = payload.sub_recetas.find((s) => s.sub_receta_id === 2);
    expect(bizcocho).toEqual({
      sub_receta_id: 1,
      cantidad: 10,
      notas: "Bizcocho",
    });
    expect(crema).toEqual({
      sub_receta_id: 2,
      cantidad: 750,
      notas: "Relleno + Cobertura",
    });
    expect(payload.costos_extra).toHaveLength(2);
  });

  it("builds order prefill with recipe layers and free extras summing to final price", () => {
    const result = makeSampleModularResult();
    const prefill = buildModularOrderPrefill(
      "Torta Red Velvet Especial",
      result,
      sampleExtras,
    );

    expect(prefill.items).toHaveLength(5);
    const recipeItems = prefill.items.filter((i) => i.tipo === "receta");
    const freeItems = prefill.items.filter((i) => i.tipo === "libre");
    expect(recipeItems).toHaveLength(3);
    expect(freeItems).toHaveLength(2);

    const totalSum = prefill.items.reduce((acc, i) => acc + i.subtotal_cop, 0);
    expect(totalSum).toBe(result.precio_sugerido);
    expect(recipeItems[0].nombre).toContain("Bizcocho");
    expect(recipeItems[0].receta_id).toBe(1);
    expect(freeItems[0].nombre).toBe("Caja alta con ventana");
    expect(freeItems[0].subtotal_cop).toBe(6000);
  });

  it("builds formatted WhatsApp quote with layers, pan summary, COP price, and deposit", () => {
    const result = makeSampleModularResult();
    const text = buildModularWhatsAppText(
      "Torta Red Velvet Especial",
      result,
      "Molde 20 cm × 10 cm",
      50,
    );

    expect(text).toContain("*Producto:* Torta Red Velvet Especial");
    expect(text).toContain("20 porciones (Molde 20 cm × 10 cm)");
    expect(text).toContain("Bizcocho: Bizcocho Red Velvet");
    expect(text).toContain("Relleno: Crema de Queso");
    expect(text).toContain("Cobertura: Crema de Queso");
    expect(text).toContain("119.000");
    expect(text).toContain("Reserva (50%)");
    expect(text).toContain("59.500");
  });
});
