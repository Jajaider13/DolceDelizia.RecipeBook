const copIntFormatter = new Intl.NumberFormat("es-CO", {
  maximumFractionDigits: 0,
});

const copDecimalFormatter = new Intl.NumberFormat("es-CO", {
  minimumFractionDigits: 1,
  maximumFractionDigits: 2,
});

export function formatCOP(amount: number | null | undefined): string {
  if (amount == null || Number.isNaN(amount)) return "$ 0";
  const rounded = Math.round(amount);
  const abs = Math.abs(rounded);
  const formatted = copIntFormatter.format(abs);
  return rounded < 0 ? `-$ ${formatted}` : `$ ${formatted}`;
}

export function formatUnitCOP(amount: number | null | undefined, unit: string): string {
  if (amount == null || Number.isNaN(amount) || amount <= 0) return "Sin precio";
  if (amount < 10) {
    return `$ ${copDecimalFormatter.format(amount)} / ${unit}`;
  }
  return `$ ${copIntFormatter.format(Math.round(amount))} / ${unit}`;
}

export function formatPct(pct: number | null | undefined): string {
  if (pct == null || Number.isNaN(pct)) return "0%";
  const rounded = Math.round(pct * 10) / 10;
  return `${rounded.toLocaleString("es-CO", { maximumFractionDigits: 1 })}%`;
}
