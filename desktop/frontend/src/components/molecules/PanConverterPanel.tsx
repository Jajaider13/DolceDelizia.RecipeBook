import { useEffect, useMemo, useRef, useState } from "react";
import { CircleDot, Plus, Trash2 } from "lucide-react";
import {
  calculateRoundPanConversion,
  PAN_DIAMETER_PRESETS,
  type RoundPan,
} from "../../lib/panConverter";
import { Badge } from "../atoms/Badge";
import { Button, IconButton } from "../atoms/Button";
import { Field, NumberInput } from "../atoms/Field";

interface Props {
  baseDiameter?: number | null;
  baseHeight?: number | null;
  baseYield?: number;
  yieldUnit?: string;
  onFactorChange: (factor: number, summary: string) => void;
}

export function PanConverterPanel({
  baseDiameter,
  baseHeight,
  baseYield,
  yieldUnit,
  onFactorChange,
}: Props) {
  const [baseDiam, setBaseDiam] = useState<number | undefined>(
    baseDiameter && baseDiameter > 0 ? baseDiameter : 20,
  );
  const [baseAlto, setBaseAlto] = useState<number | undefined>(
    baseHeight && baseHeight > 0 ? baseHeight : undefined,
  );
  const [targets, setTargets] = useState<RoundPan[]>([
    {
      diametroCm: baseDiameter && baseDiameter > 0 ? baseDiameter : 20,
      altoCm: baseHeight && baseHeight > 0 ? baseHeight : undefined,
      cantidad: 1,
    },
  ]);

  // Sincronizar molde base cuando cambia la receta seleccionada
  useEffect(() => {
    const nextDiam = baseDiameter && baseDiameter > 0 ? baseDiameter : 20;
    const nextAlto = baseHeight && baseHeight > 0 ? baseHeight : undefined;
    setBaseDiam(nextDiam);
    setBaseAlto(nextAlto);
    setTargets([{ diametroCm: nextDiam, altoCm: nextAlto, cantidad: 1 }]);
  }, [baseDiameter, baseHeight]);

  const conversion = useMemo(
    () =>
      calculateRoundPanConversion(
        { diametroCm: baseDiam ?? 0, altoCm: baseAlto },
        targets,
      ),
    [baseDiam, baseAlto, targets],
  );

  const lastEmittedRef = useRef<string>("");
  useEffect(() => {
    if (!conversion.valid) return;
    const key = `${conversion.factor}|${conversion.summary}`;
    if (key !== lastEmittedRef.current) {
      lastEmittedRef.current = key;
      onFactorChange(conversion.factor, conversion.summary);
    }
  }, [conversion.valid, conversion.factor, conversion.summary, onFactorChange]);

  const addTarget = () => {
    setTargets((prev) => [
      ...prev,
      { diametroCm: 14, altoCm: baseAlto, cantidad: 1 },
    ]);
  };

  const updateTarget = (idx: number, patch: Partial<RoundPan>) => {
    setTargets((prev) =>
      prev.map((row, i) => (i === idx ? { ...row, ...patch } : row)),
    );
  };

  const removeTarget = (idx: number) => {
    setTargets((prev) => prev.filter((_, i) => i !== idx));
  };

  const estYield =
    baseYield && baseYield > 0
      ? Math.round(baseYield * conversion.factor * 10) / 10
      : null;

  return (
    <div className="rounded-card border border-brand-light bg-surface-subtle/60 p-3.5 space-y-3.5">
      {/* Molde base */}
      <div className="space-y-2">
        <div className="flex items-center justify-between gap-2">
          <span className="text-caption font-medium text-txt-main flex items-center gap-1.5">
            <CircleDot className="w-3.5 h-3.5 text-brand-600" aria-hidden />
            Molde redondo base de la receta
          </span>
          {!baseDiameter && (
            <Badge size="sm" variant="subtle">
              Al vuelo
            </Badge>
          )}
        </div>

        <div className="grid grid-cols-2 gap-2.5">
          <Field label="Diámetro (cm)" htmlFor="pan-base-d">
            <NumberInput
              id="pan-base-d"
              value={baseDiam}
              onValueChange={setBaseDiam}
              placeholder="20"
            />
          </Field>
          <Field label="Alto (cm, opc.)" htmlFor="pan-base-h">
            <NumberInput
              id="pan-base-h"
              value={baseAlto}
              onValueChange={setBaseAlto}
              placeholder="Ej. 8"
            />
          </Field>
        </div>

        <div className="flex flex-wrap gap-1">
          {PAN_DIAMETER_PRESETS.map((d) => (
            <button
              key={d}
              type="button"
              onClick={() => setBaseDiam(d)}
              className={`px-2 py-0.5 rounded-badge text-caption font-mono border transition-colors cursor-pointer ${
                baseDiam === d
                  ? "bg-brand-600 text-txt-inverse border-brand-600"
                  : "bg-surface text-txt-muted border-brand-light hover:border-brand-medium"
              }`}
            >
              Ø{d}
            </button>
          ))}
        </div>
      </div>

      {/* Moldes destino */}
      <div className="space-y-2 pt-2.5 border-t border-brand-light">
        <div className="flex items-center justify-between gap-2">
          <span className="text-caption font-medium text-txt-main">
            Molde(s) destino (1 o varios pisos)
          </span>
          <Button
            size="sm"
            variant="secondary"
            icon={<Plus className="w-3.5 h-3.5" />}
            onClick={addTarget}
          >
            Agregar piso
          </Button>
        </div>

        <div className="space-y-2">
          {targets.map((t, idx) => (
            <div
              key={idx}
              className="grid grid-cols-12 gap-2 items-end rounded-control bg-surface border border-brand-light p-2"
            >
              <div className="col-span-4">
                <Field label="Ø (cm)">
                  <NumberInput
                    aria-label={`Diámetro destino ${idx + 1}`}
                    value={t.diametroCm || undefined}
                    onValueChange={(v) =>
                      updateTarget(idx, { diametroCm: v ?? 0 })
                    }
                    placeholder="24"
                  />
                </Field>
              </div>
              <div className="col-span-4">
                <Field label="Alto (cm)">
                  <NumberInput
                    aria-label={`Alto destino ${idx + 1}`}
                    value={t.altoCm}
                    onValueChange={(v) => updateTarget(idx, { altoCm: v })}
                    placeholder="Igual"
                  />
                </Field>
              </div>
              <div className="col-span-3">
                <Field label="Cant.">
                  <NumberInput
                    aria-label={`Cantidad moldes ${idx + 1}`}
                    value={t.cantidad ?? 1}
                    onValueChange={(v) =>
                      updateTarget(idx, { cantidad: v ?? 1 })
                    }
                    placeholder="1"
                  />
                </Field>
              </div>
              <div className="col-span-1 flex justify-end pb-1">
                {targets.length > 1 && (
                  <IconButton
                    size="sm"
                    variant="danger"
                    aria-label={`Quitar molde ${idx + 1}`}
                    onClick={() => removeTarget(idx)}
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </IconButton>
                )}
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Resultado */}
      {conversion.valid && (
        <div className="rounded-control bg-brand-50 border border-brand-200 px-3 py-2.5 flex flex-wrap items-center justify-between gap-2">
          <div className="min-w-0">
            <p className="text-caption font-medium text-brand-700 truncate">
              {conversion.summary}
            </p>
            {estYield !== null && (
              <p className="text-caption text-txt-muted font-mono">
                Rendimiento estimado: {estYield} {yieldUnit || ""}
              </p>
            )}
          </div>
          <Badge variant="brand" className="font-mono">
            Factor x{conversion.factor}
          </Badge>
        </div>
      )}
    </div>
  );
}
