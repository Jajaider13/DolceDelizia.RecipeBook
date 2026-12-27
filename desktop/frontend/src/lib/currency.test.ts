import { describe, expect, it } from "vitest";
import { formatCOP, formatPct, formatUnitCOP } from "./currency";

describe("currency helpers (COP)", () => {
  it("formatea montos positivos, cero y negativos sin decimales", () => {
    expect(formatCOP(0)).toBe("$ 0");
    expect(formatCOP(85000)).toBe("$ 85.000");
    expect(formatCOP(83333.4)).toBe("$ 83.333");
    expect(formatCOP(-5000)).toBe("-$ 5.000");
    expect(formatCOP(null)).toBe("$ 0");
    expect(formatCOP(undefined)).toBe("$ 0");
  });

  it("formatea costos unitarios pequeños con decimales y grandes como enteros", () => {
    expect(formatUnitCOP(0, "g")).toBe("Sin precio");
    expect(formatUnitCOP(36, "g")).toBe("$ 36 / g");
    expect(formatUnitCOP(4.5, "g")).toBe("$ 4,5 / g");
  });

  it("formatea porcentajes redondeados a 1 decimal", () => {
    expect(formatPct(30)).toBe("30%");
    expect(formatPct(29.86)).toBe("29,9%");
    expect(formatPct(null)).toBe("0%");
  });
});
