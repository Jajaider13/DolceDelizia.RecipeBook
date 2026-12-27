import { describe, expect, it } from "vitest";
import { convertQuantity, evaluateRecipeStock } from "./stockCheck";
import type { PantryItem } from "../features/pantry/types";

describe("stockCheck helpers", () => {
  it("convierte unidades compatibles de masa, volumen y conteo", () => {
    expect(convertQuantity(1.5, "kg", "g")).toBe(1500);
    expect(convertQuantity(2, "l", "ml")).toBe(2000);
    expect(convertQuantity(6, "unidades", "ud")).toBe(6);
    expect(convertQuantity(100, "g", "ml")).toBeNull();
  });

  it("evalúa stock suficiente, parcial, faltante e incompatible", () => {
    const ingredientMap = new Map<number, string>([
      [1, "Harina"],
      [2, "Azúcar"],
      [3, "Cacao"],
      [4, "Leche"],
    ]);

    const pantry: PantryItem[] = [
      {
        id: 1,
        ingrediente_id: 1,
        nombre: "Harina",
        categoria: "reposteria",
        cantidad: 1,
        unidad: "kg",
        punto_reorden: 200,
        en_stock: true,
        stock_bajo: false,
        created_at: "",
        updated_at: "",
      },
      {
        id: 2,
        nombre: "azucar",
        categoria: "reposteria",
        cantidad: 200,
        unidad: "g",
        punto_reorden: 100,
        en_stock: true,
        stock_bajo: false,
        created_at: "",
        updated_at: "",
      },
      {
        id: 3,
        ingrediente_id: 4,
        nombre: "Leche",
        categoria: "lacteos",
        cantidad: 2,
        unidad: "ud",
        punto_reorden: 1,
        en_stock: true,
        stock_bajo: false,
        created_at: "",
        updated_at: "",
      },
    ];

    const summary = evaluateRecipeStock(
      [
        { ingrediente_id: 1, cantidad_total: 500, unidad: "g" },
        { ingrediente_id: 2, cantidad_total: 500, unidad: "g" },
        { ingrediente_id: 3, cantidad_total: 100, unidad: "g" },
        { ingrediente_id: 4, cantidad_total: 250, unidad: "ml" },
      ],
      ingredientMap,
      pantry,
    );

    expect(summary.canMake).toBe(false);
    expect(summary.byIngredientId.get(1)?.status).toBe("ok");
    expect(summary.byIngredientId.get(2)?.status).toBe("short");
    expect(summary.byIngredientId.get(2)?.missing).toBe(300);
    expect(summary.byIngredientId.get(3)?.status).toBe("missing");
    expect(summary.byIngredientId.get(4)?.status).toBe("unknown");
    expect(summary.shoppingList).toHaveLength(2);
  });
});
