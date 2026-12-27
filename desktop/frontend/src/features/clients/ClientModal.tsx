import { useEffect, useState } from "react";
import { AlertTriangle, Cake, Plus, Trash2 } from "lucide-react";
import {
  Alert,
  Button,
  Field,
  IconButton,
  Input,
  Modal,
  NumberInput,
  Select,
  Textarea,
} from "../../components";
import { MONTH_NAMES } from "./clientUtils";
import type {
  Client,
  SaveClientInput,
  SpecialDate,
  SpecialDateType,
} from "./types";

interface Props {
  open: boolean;
  initial?: Client | null;
  onClose: () => void;
  onSave: (data: SaveClientInput) => Promise<void>;
}

interface DateRow {
  uid: string;
  etiqueta: string;
  tipo: SpecialDateType;
  mes: number;
  dia: number | undefined;
  anio: number | undefined;
  notas: string;
}

function makeUid(): string {
  return `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
}

export function ClientModal({ open, initial, onClose, onSave }: Props) {
  const [nombre, setNombre] = useState("");
  const [telefono, setTelefono] = useState("");
  const [instagram, setInstagram] = useState("");
  const [direccion, setDireccion] = useState("");
  const [alergias, setAlergias] = useState("");
  const [gustos, setGustos] = useState("");
  const [notas, setNotas] = useState("");
  const [dates, setDates] = useState<DateRow[]>([]);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setError(null);
    if (initial) {
      setNombre(initial.nombre);
      setTelefono(initial.telefono ?? "");
      setInstagram(initial.instagram ?? "");
      setDireccion(initial.direccion ?? "");
      setAlergias(initial.alergias ?? "");
      setGustos(initial.gustos ?? "");
      setNotas(initial.notas ?? "");
      setDates(
        (initial.fechas_especiales ?? []).map((d, i) => ({
          uid: `edit-${d.id ?? i}`,
          etiqueta: d.etiqueta,
          tipo: d.tipo,
          mes: d.mes,
          dia: d.dia,
          anio: d.anio ?? undefined,
          notas: d.notas ?? "",
        })),
      );
    } else {
      setNombre("");
      setTelefono("");
      setInstagram("");
      setDireccion("");
      setAlergias("");
      setGustos("");
      setNotas("");
      setDates([]);
    }
  }, [open, initial]);

  const addDate = () => {
    setDates((prev) => [
      ...prev,
      {
        uid: makeUid(),
        etiqueta: prev.length === 0 ? "Cumpleaños" : "Fecha especial",
        tipo: "cumpleanos",
        mes: new Date().getMonth() + 1,
        dia: new Date().getDate(),
        anio: undefined,
        notas: "",
      },
    ]);
  };

  const updateDate = (uid: string, patch: Partial<DateRow>) => {
    setDates((prev) =>
      prev.map((row) => (row.uid === uid ? { ...row, ...patch } : row)),
    );
  };

  const removeDate = (uid: string) => {
    setDates((prev) => prev.filter((row) => row.uid !== uid));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!nombre.trim()) {
      setError("El nombre del cliente es obligatorio.");
      return;
    }

    const cleanDates: SpecialDate[] = [];
    for (const d of dates) {
      if (!d.etiqueta.trim()) {
        setError("Cada fecha especial debe tener una etiqueta (ej. Cumpleaños).");
        return;
      }
      const dia = Math.round(d.dia ?? 0);
      if (dia < 1 || dia > 31) {
        setError(`Día inválido para "${d.etiqueta}".`);
        return;
      }
      cleanDates.push({
        etiqueta: d.etiqueta.trim(),
        tipo: d.tipo,
        mes: d.mes,
        dia,
        anio: d.anio && d.anio >= 1900 ? Math.round(d.anio) : null,
        notas: d.notas.trim() || undefined,
      });
    }

    setSaving(true);
    setError(null);
    try {
      await onSave({
        nombre: nombre.trim(),
        telefono: telefono.trim(),
        instagram: instagram.trim(),
        direccion: direccion.trim(),
        alergias: alergias.trim(),
        gustos: gustos.trim(),
        notas: notas.trim(),
        fechas_especiales: cleanDates,
      });
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error guardando cliente");
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={initial ? "Editar cliente" : "Nuevo cliente"}
      size="lg"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <Field label="Nombre completo *" htmlFor="cl-nombre">
            <Input
              id="cl-nombre"
              value={nombre}
              onChange={(e) => setNombre(e.target.value)}
              placeholder="Ej. Laura Gómez"
              required
            />
          </Field>
          <Field label="WhatsApp / Teléfono" htmlFor="cl-tel">
            <Input
              id="cl-tel"
              value={telefono}
              onChange={(e) => setTelefono(e.target.value)}
              placeholder="Ej. 300 123 4567"
            />
          </Field>
          <Field label="Instagram" htmlFor="cl-ig">
            <Input
              id="cl-ig"
              value={instagram}
              onChange={(e) => setInstagram(e.target.value)}
              placeholder="@usuario"
            />
          </Field>
          <Field label="Dirección habitual de entrega" htmlFor="cl-dir">
            <Input
              id="cl-dir"
              value={direccion}
              onChange={(e) => setDireccion(e.target.value)}
              placeholder="Barrio, dirección y apto"
            />
          </Field>
        </div>

        <div className="p-3.5 rounded-control bg-accent-soft/40 border border-warning/30 space-y-2">
          <div className="flex items-center gap-2 text-small font-semibold text-txt-main">
            <AlertTriangle className="w-4 h-4 text-warning shrink-0" />
            <span>Alergias y restricciones alimentarias</span>
          </div>
          <Field
            label="Alergias / ingredientes prohibidos"
            htmlFor="cl-alergias"
            hint="Si llenas este campo, verás una alerta automática cada vez que crees un pedido para este cliente."
          >
            <Input
              id="cl-alergias"
              value={alergias}
              onChange={(e) => setAlergias(e.target.value)}
              placeholder="Ej. Maní, frutos secos, sin gluten, sin lactosa..."
            />
          </Field>
        </div>

        <Field
          label="Gustos y preferencias"
          htmlFor="cl-gustos"
          hint="Sabores favoritos, nivel de dulce, coberturas preferidas"
        >
          <Input
            id="cl-gustos"
            value={gustos}
            onChange={(e) => setGustos(e.target.value)}
            placeholder="Ej. Red velvet, frutos rojos, crema suave poco dulce"
          />
        </Field>

        {/* Fechas especiales */}
        <div className="space-y-2.5 pt-2 border-t border-border">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-small font-semibold text-txt-main">
              <Cake className="w-4 h-4 text-brand-600" />
              <span>Cumpleaños y fechas especiales</span>
            </div>
            <Button
              type="button"
              size="sm"
              variant="secondary"
              icon={<Plus className="w-4 h-4" />}
              onClick={addDate}
            >
              Agregar fecha
            </Button>
          </div>

          {dates.length === 0 ? (
            <p className="text-caption text-txt-muted">
              Agrega cumpleaños (propio, hijos, pareja) o aniversarios para recibir recordatorios en el Inicio.
            </p>
          ) : (
            <div className="space-y-2.5">
              {dates.map((d, idx) => (
                <div
                  key={d.uid}
                  className="p-3 rounded-control bg-surface-subtle border border-border space-y-2"
                >
                  <div className="flex items-center gap-2">
                    <div className="flex-1">
                      <Input
                        aria-label={`Etiqueta de fecha ${idx + 1}`}
                        value={d.etiqueta}
                        onChange={(e) =>
                          updateDate(d.uid, { etiqueta: e.target.value })
                        }
                        placeholder="Ej. Cumpleaños hija Sofía"
                      />
                    </div>
                    <Select
                      aria-label={`Tipo de fecha ${idx + 1}`}
                      value={d.tipo}
                      onChange={(e) =>
                        updateDate(d.uid, {
                          tipo: e.target.value as SpecialDateType,
                        })
                      }
                      className="w-40"
                    >
                      <option value="cumpleanos">Cumpleaños</option>
                      <option value="aniversario">Aniversario</option>
                      <option value="otro">Otra fecha</option>
                    </Select>
                    <IconButton
                      type="button"
                      aria-label={`Eliminar fecha ${d.etiqueta || idx + 1}`}
                      variant="ghost"
                      onClick={() => removeDate(d.uid)}
                    >
                      <Trash2 className="w-4 h-4 text-danger" />
                    </IconButton>
                  </div>

                  <div className="grid grid-cols-3 gap-2">
                    <Field label="Mes">
                      <Select
                        aria-label={`Mes de fecha ${idx + 1}`}
                        value={d.mes}
                        onChange={(e) =>
                          updateDate(d.uid, { mes: Number(e.target.value) })
                        }
                      >
                        {MONTH_NAMES.map((m, mIdx) => (
                          <option key={m} value={mIdx + 1}>
                            {m.charAt(0).toUpperCase() + m.slice(1)}
                          </option>
                        ))}
                      </Select>
                    </Field>
                    <Field label="Día">
                      <NumberInput
                        aria-label={`Día de fecha ${idx + 1}`}
                        value={d.dia}
                        onValueChange={(v) => updateDate(d.uid, { dia: v })}
                        placeholder="15"
                      />
                    </Field>
                    <Field label="Año (opcional)">
                      <NumberInput
                        aria-label={`Año de fecha ${idx + 1}`}
                        value={d.anio}
                        onValueChange={(v) => updateDate(d.uid, { anio: v })}
                        placeholder="1995"
                      />
                    </Field>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        <Field label="Notas internas" htmlFor="cl-notas">
          <Textarea
            id="cl-notas"
            value={notas}
            onChange={(e) => setNotas(e.target.value)}
            rows={2}
            placeholder="Preferencias de entrega, horario, cómo nos conoció..."
          />
        </Field>

        <div className="flex justify-end gap-2 pt-2 border-t border-border">
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? "Guardando..." : initial ? "Guardar cambios" : "Crear cliente"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
