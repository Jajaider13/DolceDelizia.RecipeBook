import { RotateCcw, Save, SlidersHorizontal } from "lucide-react";
import { Button, Field, NumberInput } from "../../../components";
import { formatPct } from "../../../lib/currency";

export interface MarginDraft {
  margen_ganancia_pct: number;
  crecimiento_pct: number;
  servicios_pct: number;
  comision_pct: number;
  precio_venta_simulado?: number;
}

interface Props {
  value: MarginDraft;
  onChange: (next: MarginDraft) => void;
  onReset: () => void;
  onSaveMargins?: () => Promise<void>;
  onSaveFixedPrice?: () => Promise<void>;
  saving?: boolean;
  showServicesPct?: boolean;
  dirty?: boolean;
}

export function MarginControls({
  value,
  onChange,
  onReset,
  onSaveMargins,
  onSaveFixedPrice,
  saving = false,
  showServicesPct = true,
  dirty = false,
}: Props) {
  const sumSalePct =
    (value.margen_ganancia_pct || 0) +
    (value.crecimiento_pct || 0) +
    (value.comision_pct || 0);
  const invalidSum = sumSalePct >= 95;

  const setField = <K extends keyof MarginDraft>(k: K, v: MarginDraft[K]) => {
    onChange({ ...value, [k]: v });
  };

  return (
    <div className="rounded-card border border-brand-light bg-surface-subtle/70 p-4 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <SlidersHorizontal className="w-4 h-4 text-brand-600" aria-hidden />
          <h4 className="font-heading text-h3 text-txt-main">
            Ajustar márgenes y precio en vivo
          </h4>
        </div>
        {dirty && (
          <Button
            size="sm"
            variant="secondary"
            icon={<RotateCcw className="w-3.5 h-3.5" />}
            onClick={onReset}
          >
            Restablecer
          </Button>
        )}
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
        <Field label="Ganancia sobre venta (%)" htmlFor="mc-ganancia">
          <div className="space-y-1.5">
            <NumberInput
              id="mc-ganancia"
              value={value.margen_ganancia_pct}
              onValueChange={(v) => setField("margen_ganancia_pct", v ?? 0)}
              placeholder="0"
            />
            <input
              type="range"
              min={0}
              max={80}
              step={1}
              aria-label="Deslizador de ganancia"
              value={Math.min(80, Math.max(0, value.margen_ganancia_pct || 0))}
              onChange={(e) =>
                setField("margen_ganancia_pct", Number(e.target.value))
              }
              className="w-full accent-brand-600 cursor-pointer"
            />
          </div>
        </Field>

        <Field label="Fondo crecimiento (%)" htmlFor="mc-crecimiento">
          <div className="space-y-1.5">
            <NumberInput
              id="mc-crecimiento"
              value={value.crecimiento_pct}
              onValueChange={(v) => setField("crecimiento_pct", v ?? 0)}
              placeholder="0"
            />
            <input
              type="range"
              min={0}
              max={40}
              step={1}
              aria-label="Deslizador de crecimiento"
              value={Math.min(40, Math.max(0, value.crecimiento_pct || 0))}
              onChange={(e) =>
                setField("crecimiento_pct", Number(e.target.value))
              }
              className="w-full accent-brand-500 cursor-pointer"
            />
          </div>
        </Field>

        {showServicesPct && (
          <Field label="Servicios (% sobre MP)" htmlFor="mc-servicios">
            <NumberInput
              id="mc-servicios"
              value={value.servicios_pct}
              onValueChange={(v) => setField("servicios_pct", v ?? 0)}
              placeholder="0"
            />
          </Field>
        )}

        <Field label="Comisión / impuesto (%)" htmlFor="mc-comision">
          <NumberInput
            id="mc-comision"
            value={value.comision_pct}
            onValueChange={(v) => setField("comision_pct", v ?? 0)}
            placeholder="0"
          />
        </Field>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end pt-1 border-t border-brand-light/70">
        <Field
          label="Probar / fijar precio de venta (COP)"
          htmlFor="mc-precio-fijo"
          hint="Opcional: escribe cuánto quieres cobrar para ver tu ganancia real exacta"
          className="sm:col-span-6"
        >
          <NumberInput
            id="mc-precio-fijo"
            value={value.precio_venta_simulado}
            onValueChange={(v) => setField("precio_venta_simulado", v)}
            placeholder="Ej. 85000"
          />
        </Field>

        <div className="sm:col-span-6 flex flex-wrap justify-end gap-2">
          {onSaveMargins && (
            <Button
              size="sm"
              variant="secondary"
              icon={<Save className="w-3.5 h-3.5" />}
              disabled={invalidSum}
              loading={saving}
              onClick={onSaveMargins}
            >
              Guardar márgenes en receta
            </Button>
          )}
          {onSaveFixedPrice && (
            <Button
              size="sm"
              variant="primary"
              icon={<Save className="w-3.5 h-3.5" />}
              disabled={!value.precio_venta_simulado || value.precio_venta_simulado <= 0}
              loading={saving}
              onClick={onSaveFixedPrice}
            >
              Fijar precio en receta
            </Button>
          )}
        </div>
      </div>

      {invalidSum && (
        <p className="text-caption text-danger font-medium">
          Ganancia + Crecimiento + Comisión suman {formatPct(sumSalePct)}. Con margen real sobre venta deben sumar menos de 95%.
        </p>
      )}
    </div>
  );
}
