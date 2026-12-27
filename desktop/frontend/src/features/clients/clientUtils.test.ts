import { describe, expect, it } from "vitest";
import {
  buildReminderWhatsAppText,
  formatDaysUntilLabel,
  formatSpecialDate,
} from "./clientUtils";
import type { UpcomingReminder } from "./types";

describe("clientUtils", () => {
  it("formats special dates in Spanish with optional year", () => {
    expect(formatSpecialDate(5, 14)).toBe("14 de mayo");
    expect(formatSpecialDate(1, 3, 1995)).toBe("3 de enero (1995)");
  });

  it("formats countdown labels clearly", () => {
    expect(formatDaysUntilLabel(0)).toBe("¡Hoy!");
    expect(formatDaysUntilLabel(1)).toBe("Mañana");
    expect(formatDaysUntilLabel(7)).toBe("En 7 días");
  });

  it("builds a warm WhatsApp reminder message mentioning occasion and tastes", () => {
    const reminder: UpcomingReminder = {
      fecha_id: 1,
      cliente_id: 10,
      cliente_nombre: "Laura Gómez",
      cliente_telefono: "3001112233",
      cliente_gustos: "Frutos rojos, poco dulce",
      etiqueta: "Cumpleaños hija Sofía",
      tipo: "cumpleanos",
      mes: 1,
      dia: 10,
      proxima_fecha: "2027-01-10",
      dias_restantes: 14,
    };

    const msg = buildReminderWhatsAppText(reminder);
    expect(msg).toContain("Laura");
    expect(msg).toContain("Cumpleaños hija Sofía");
    expect(msg).toContain("10 de enero");
    expect(msg).toContain("Dolce Delizia");
    expect(msg).toContain("Frutos rojos, poco dulce");
  });
});
