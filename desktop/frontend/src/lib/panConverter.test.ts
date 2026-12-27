import { describe, expect, it } from "vitest";
import { calculateRoundPanConversion } from "./panConverter";

describe("panConverter (moldes redondos y multipiso)", () => {
  it("devuelve factor 1 para el mismo molde", () => {
    const res = calculateRoundPanConversion(
      { diametroCm: 20, altoCm: 8 },
      [{ diametroCm: 20, altoCm: 8, cantidad: 1 }],
    );
    expect(res.valid).toBe(true);
    expect(res.factor).toBe(1);
  });

  it("calcula el factor exacto por cambio de diámetro", () => {
    const res = calculateRoundPanConversion(
      { diametroCm: 20, altoCm: 8 },
      [{ diametroCm: 24, altoCm: 8, cantidad: 1 }],
    );
    expect(res.valid).toBe(true);
    expect(res.factor).toBe(1.44);
  });

  it("calcula el factor considerando diámetro y altura distinta", () => {
    const res = calculateRoundPanConversion(
      { diametroCm: 20, altoCm: 8 },
      [{ diametroCm: 16, altoCm: 12, cantidad: 1 }],
    );
    expect(res.valid).toBe(true);
    expect(res.factor).toBe(0.96);
  });

  it("soporta múltiples moldes iguales y tortas de 2 pisos", () => {
    const twoSmall = calculateRoundPanConversion(
      { diametroCm: 20, altoCm: 8 },
      [{ diametroCm: 16, altoCm: 8, cantidad: 2 }],
    );
    expect(twoSmall.factor).toBe(1.28);

    const twoTier = calculateRoundPanConversion(
      { diametroCm: 20, altoCm: 8 },
      [
        { diametroCm: 20, altoCm: 10, cantidad: 1 },
        { diametroCm: 14, altoCm: 10, cantidad: 1 },
      ],
    );
    expect(twoTier.valid).toBe(true);
    expect(twoTier.factor).toBe(1.86);
    expect(twoTier.summary).toContain("Ø20×10");
    expect(twoTier.summary).toContain("Ø14×10");
  });

  it("funciona sin altura ingresada (solo por área) y valida entradas inválidas", () => {
    const areaOnly = calculateRoundPanConversion(
      { diametroCm: 20 },
      [{ diametroCm: 24, cantidad: 1 }],
    );
    expect(areaOnly.valid).toBe(true);
    expect(areaOnly.factor).toBe(1.44);

    const invalid = calculateRoundPanConversion(
      { diametroCm: 0 },
      [{ diametroCm: 20, cantidad: 1 }],
    );
    expect(invalid.valid).toBe(false);
    expect(invalid.factor).toBe(1);
  });
});
