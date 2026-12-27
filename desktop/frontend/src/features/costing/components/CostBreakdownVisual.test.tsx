import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { CostBreakdownVisual } from "./CostBreakdownVisual";
import type { CostResult } from "../types";

const sampleResult: CostResult = {
  receta_id: 1,
  nombre: "Torta Chocolate",
  factor: 1,
  rendimiento_esperado: 10,
  unidad_rendimiento: "porciones",
  moneda: "COP",
  configurado: true,
  costo_incompleto: false,
  usa_estimados: true,
  usa_costo_estimado_receta: false,
  alertas: ["El margen real está por debajo de tu objetivo."],
  tiempo_activo_min: 60,
  tiempo_horno_min: 40,
  tiempo_incluye_subrecetas: false,
  parametros_aplicados: {
    modo_servicios: "porcentaje",
    tarifa_hora_trabajo: 15000,
    servicios_pct: 10,
    costo_hora_horno: 0,
    gastos_fijos_mensuales: 0,
    horas_productivas_mes: 0,
    merma_cocina_pct: 0,
    crecimiento_pct: 10,
    margen_ganancia_pct: 30,
    margen_minimo_alerta_pct: 20,
    comision_pct: 0,
    redondeo_cop: 500,
  },
  costo_materia_prima: 30000,
  costo_extras: 5000,
  costo_bruto: 35000,
  costo_bruto_por_unidad: 3500,
  costo_merma_cocina: 0,
  costo_mano_obra: 15000,
  costo_servicios: 3000,
  costo_operativo_total: 53000,
  costo_por_unidad: 5300,
  precio_base_sin_redondeo: 88333,
  precio_sugerido: 88500,
  precio_sugerido_por_unidad: 8850,
  ajuste_redondeo: 167,
  fondo_crecimiento_cop: 8850,
  comision_cop: 0,
  ganancia_sugerida_cop: 26650,
  ganancia_sugerida_por_unidad: 2665,
  margen_ganancia_efectivo_pct: 30.1,
  desglose_precio_sugerido: [
    {
      clave: "materia_prima",
      etiqueta: "Materia prima",
      monto_cop: 30000,
      pct_del_precio: 33.9,
      explicacion: "Ingredientes directos",
      tono: "mint",
    },
    {
      clave: "ganancia_neta",
      etiqueta: "Ganancia neta",
      monto_cop: 26650,
      pct_del_precio: 30.1,
      explicacion: "Utilidad libre",
      tono: "success",
    },
  ],
  precio_fijado_eval: {
    precio_fijado: 80000,
    precio_por_unidad: 8000,
    diferencia_vs_sugerido: -8500,
    fondo_crecimiento_cop: 8000,
    comision_cop: 0,
    ganancia_real_cop: 19000,
    ganancia_real_por_unidad: 1900,
    margen_real_pct: 23.8,
    estado_margen: "atencion",
    es_simulado: false,
    desglose: [
      {
        clave: "materia_prima",
        etiqueta: "Materia prima",
        monto_cop: 30000,
        pct_del_precio: 37.5,
        explicacion: "Ingredientes directos",
        tono: "mint",
      },
      {
        clave: "ganancia_neta",
        etiqueta: "Ganancia neta",
        monto_cop: 19000,
        pct_del_precio: 23.8,
        explicacion: "Utilidad libre",
        tono: "warning",
      },
    ],
  },
  estado_margen: "atencion",
};

describe("CostBreakdownVisual", () => {
  it("muestra desglose, alertas, badge de estimados y permite alternar entre fijado y sugerido", () => {
    render(<CostBreakdownVisual result={sampleResult} />);

    expect(screen.getByText("Qué se cobra y por qué")).toBeInTheDocument();
    expect(screen.getByText("Incluye estimados")).toBeInTheDocument();
    expect(screen.getByText("$ 80.000")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("radio", { name: "Precio sugerido" }));
    expect(screen.getByText("$ 88.500")).toBeInTheDocument();
  });
});
