import type { PantryItem } from "../features/pantry/types";
import type { ConsolidatedIngredient } from "../features/recipes/types";

export type StockItemStatus = "ok" | "short" | "missing" | "unknown";

export interface StockCheckItem {
  ingrediente_id: number;
  nombre: string;
  required: number;
  unidad: string;
  available: number;
  missing: number;
  status: StockItemStatus;
  pantryNote?: string;
}

export interface StockCheckSummary {
  canMake: boolean;
  hasShortage: boolean;
  items: StockCheckItem[];
  byIngredientId: Map<number, StockCheckItem>;
  shoppingList: StockCheckItem[];
  okCount: number;
  missingCount: number;
  unknownCount: number;
}

const MASS_TO_G: Record<string, number> = {
  mg: 0.001,
  g: 1,
  gr: 1,
  gramo: 1,
  gramos: 1,
  kg: 1000,
  kilo: 1000,
  kilos: 1000,
};

const VOLUME_TO_ML: Record<string, number> = {
  ml: 1,
  l: 1000,
  lt: 1000,
  litro: 1000,
  litros: 1000,
};

const COUNT_UNITS = new Set(["ud", "und", "u", "unidad", "unidades"]);

function normalizeText(s: string): string {
  return s
    .trim()
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "");
}

function round2(n: number): number {
  return Math.round(n * 100) / 100;
}

export function convertQuantity(
  qty: number,
  fromUnit: string,
  toUnit: string,
): number | null {
  const from = normalizeText(fromUnit);
  const to = normalizeText(toUnit);
  if (!from || !to) return null;
  if (from === to) return qty;

  if (from in MASS_TO_G && to in MASS_TO_G) {
    return (qty * MASS_TO_G[from]) / MASS_TO_G[to];
  }
  if (from in VOLUME_TO_ML && to in VOLUME_TO_ML) {
    return (qty * VOLUME_TO_ML[from]) / VOLUME_TO_ML[to];
  }
  if (COUNT_UNITS.has(from) && COUNT_UNITS.has(to)) {
    return qty;
  }
  return null;
}

export function evaluateRecipeStock(
  consolidated: ConsolidatedIngredient[],
  ingredientMap: Map<number, string>,
  pantryItems: PantryItem[],
): StockCheckSummary {
  const items: StockCheckItem[] = [];
  const byIngredientId = new Map<number, StockCheckItem>();
  const shoppingList: StockCheckItem[] = [];

  let okCount = 0;
  let missingCount = 0;
  let unknownCount = 0;

  for (const req of consolidated) {
    const nombre =
      ingredientMap.get(req.ingrediente_id) ??
      `Ingrediente #${req.ingrediente_id}`;
    const normName = normalizeText(nombre);

    let matches = pantryItems.filter(
      (p) => p.ingrediente_id === req.ingrediente_id,
    );
    if (matches.length === 0) {
      matches = pantryItems.filter((p) => normalizeText(p.nombre) === normName);
    }

    let result: StockCheckItem;

    if (matches.length === 0) {
      result = {
        ingrediente_id: req.ingrediente_id,
        nombre,
        required: round2(req.cantidad_total),
        unidad: req.unidad,
        available: 0,
        missing: round2(req.cantidad_total),
        status: "missing",
        pantryNote: "No registrado en despensa",
      };
      missingCount += 1;
      shoppingList.push(result);
    } else {
      let totalCompat = 0;
      const incompatible: PantryItem[] = [];

      for (const m of matches) {
        const converted = convertQuantity(m.cantidad, m.unidad, req.unidad);
        if (converted === null) {
          incompatible.push(m);
        } else {
          totalCompat += converted;
        }
      }

      const avail = round2(totalCompat);
      const required = round2(req.cantidad_total);

      if (avail + 0.001 >= required) {
        result = {
          ingrediente_id: req.ingrediente_id,
          nombre,
          required,
          unidad: req.unidad,
          available: avail,
          missing: 0,
          status: "ok",
        };
        okCount += 1;
      } else if (incompatible.length > 0 && incompatible.some((i) => i.cantidad > 0)) {
        const note = incompatible
          .map((i) => `${i.cantidad} ${i.unidad}`)
          .join(" + ");
        result = {
          ingrediente_id: req.ingrediente_id,
          nombre,
          required,
          unidad: req.unidad,
          available: avail,
          missing: 0,
          status: "unknown",
          pantryNote: `En despensa: ${note}`,
        };
        unknownCount += 1;
      } else if (avail > 0) {
        result = {
          ingrediente_id: req.ingrediente_id,
          nombre,
          required,
          unidad: req.unidad,
          available: avail,
          missing: round2(required - avail),
          status: "short",
          pantryNote: `Disponible: ${avail} ${req.unidad}`,
        };
        missingCount += 1;
        shoppingList.push(result);
      } else {
        result = {
          ingrediente_id: req.ingrediente_id,
          nombre,
          required,
          unidad: req.unidad,
          available: 0,
          missing: required,
          status: "missing",
          pantryNote: "Agotado en despensa",
        };
        missingCount += 1;
        shoppingList.push(result);
      }
    }

    items.push(result);
    byIngredientId.set(req.ingrediente_id, result);
  }

  return {
    canMake: items.length > 0 && missingCount === 0 && unknownCount === 0,
    hasShortage: missingCount > 0,
    items,
    byIngredientId,
    shoppingList,
    okCount,
    missingCount,
    unknownCount,
  };
}
