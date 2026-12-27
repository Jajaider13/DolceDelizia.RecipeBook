import type { SpecialDateType, UpcomingReminder } from "./types";

export const MONTH_NAMES = [
  "enero",
  "febrero",
  "marzo",
  "abril",
  "mayo",
  "junio",
  "julio",
  "agosto",
  "septiembre",
  "octubre",
  "noviembre",
  "diciembre",
] as const;

export const specialDateTypeLabel: Record<SpecialDateType, string> = {
  cumpleanos: "Cumpleaños",
  aniversario: "Aniversario",
  otro: "Fecha especial",
};

export function formatSpecialDate(
  mes: number,
  dia: number,
  anio?: number | null,
): string {
  const monthName = MONTH_NAMES[mes - 1] ?? `mes ${mes}`;
  const base = `${dia} de ${monthName}`;
  return anio && anio > 0 ? `${base} (${anio})` : base;
}

export function formatDaysUntilLabel(days: number): string {
  if (days <= 0) return "¡Hoy!";
  if (days === 1) return "Mañana";
  return `En ${days} días`;
}

export function buildReminderWhatsAppText(reminder: UpcomingReminder): string {
  const firstName = reminder.cliente_nombre.trim().split(/\s+/)[0] || "hola";
  const dateText = formatSpecialDate(reminder.mes, reminder.dia);
  const lines: string[] = [
    `¡Hola ${firstName}! Te saluda *Dolce Delizia* 💕`,
    ``,
    `Pasaba a recordarte que se acerca *${reminder.etiqueta}* (${dateText}).`,
  ];

  if (reminder.cliente_gustos?.trim()) {
    lines.push(
      `Si deseas celebrar con algo especial (como ${reminder.cliente_gustos.trim()}), con gusto te ayudo a reservar con anticipación.`,
    );
  } else {
    lines.push(
      `Si deseas celebrar con una torta o postre artesanal, con gusto te ayudo a reservar tu fecha con anticipación.`,
    );
  }

  lines.push(``, `¡Quedo atenta a lo que necesites!`);
  return lines.join("\n");
}
