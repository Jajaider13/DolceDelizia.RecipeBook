import { describe, expect, it } from "vitest";
import { formatMonthLabel, shiftMonth } from "./financeUtils";

describe("financeUtils", () => {
  it("desplaza meses cruzando de año correctamente", () => {
    expect(shiftMonth("2026-01", -1)).toBe("2025-12");
    expect(shiftMonth("2026-12", 1)).toBe("2027-01");
    expect(shiftMonth("2026-06", -2)).toBe("2026-04");
  });

  it("formatea etiqueta legible del mes en español", () => {
    expect(formatMonthLabel("2026-12")).toBe("Diciembre 2026");
    expect(formatMonthLabel("2027-01")).toBe("Enero 2027");
  });
});
