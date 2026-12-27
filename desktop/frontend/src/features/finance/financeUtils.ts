import type { BadgeVariant } from "../../components";
import type { ExpenseCategory } from "./types";

const MONTHS_ES = [
  "Enero",
  "Febrero",
  "Marzo",
  "Abril",
  "Mayo",
  "Junio",
  "Julio",
  "Agosto",
  "Septiembre",
  "Octubre",
  "Noviembre",
  "Diciembre",
];

export const expenseCategoryMeta: Record<
  ExpenseCategory,
  { label: string; variant: BadgeVariant }
> = {
  insumos: { label: "Insumos", variant: "mint" },
  empaques: { label: "Empaques", variant: "berry" },
  servicios: { label: "Servicios", variant: "sky" },
  publicidad: { label: "Publicidad", variant: "accent" },
  equipos: { label: "Equipos / Moldes", variant: "brand" },
  otros: { label: "Otros", variant: "subtle" },
};

export function getCurrentMonthISO(): string {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`;
}

export function getTodayISO(): string {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}-${String(now.getDate()).padStart(2, "0")}`;
}

export function shiftMonth(ym: string, delta: number): string {
  const [y, m] = ym.split("-").map(Number);
  const dt = new Date(Date.UTC(y, m - 1 + delta, 1));
  return `${dt.getUTCFullYear()}-${String(dt.getUTCMonth() + 1).padStart(2, "0")}`;
}

export function formatMonthLabel(ym: string): string {
  const [y, m] = ym.split("-").map(Number);
  if (!y || !m || m < 1 || m > 12) return ym;
  return `${MONTHS_ES[m - 1]} ${y}`;
}
