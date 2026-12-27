import { useEffect, useState } from "react";
import { ListOrdered } from "lucide-react";
import type { Execution } from "./types";
import { executionStatusMeta } from "../../lib/executionStatus";
import { formatCOP } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  ButtonLink,
  Field,
  KeyValueRow,
  Modal,
  NumberInput,
  Textarea,
} from "../../components";

interface Props {
  execution: Execution | null;
  ingredientMap: Map<number, string>;
  onClose: () => void;
  onFinish: (
    id: number,
    payload: {
      estado: "completed" | "cancelled";
      rendimiento_real?: number;
      notas?: string;
    },
  ) => Promise<void>;
}

export function FinishExecutionModal({
  execution,
  ingredientMap,
  onClose,
  onFinish,
}: Props) {
  const [rendimientoReal, setRendimientoReal] = useState<number | undefined>(0);
  const [notas, setNotas] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (execution) {
      setRendimientoReal(
        execution.rendimiento_real ?? execution.rendimiento_esperado,
      );
      setNotas(execution.notas ?? "");
      setError(null);
    }
  }, [execution]);

  const submit = async (estado: "completed" | "cancelled") => {
    if (!execution) return;
    if (estado === "completed" && (!rendimientoReal || rendimientoReal <= 0)) {
      setError("El rendimiento real debe ser mayor a 0.");
      return;
    }
    setError(null);
    setSaving(true);
    try {
      await onFinish(execution.id, {
        estado,
        rendimiento_real: estado === "completed" ? rendimientoReal : undefined,
        notas: notas.trim(),
      });
      onClose();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error actualizando producción",
      );
    } finally {
      setSaving(false);
    }
  };

  if (!execution) return null;

  const meta = executionStatusMeta[execution.estado];

  return (
    <Modal
      open={Boolean(execution)}
      title={`Tanda #${execution.id} · ${execution.snapshot.nombre}`}
      subtitle={`Factor x${execution.factor} · Esperado: ${execution.rendimiento_esperado} ${execution.unidad_rendimiento}`}
      onClose={onClose}
      size="lg"
    >
      <div className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <div className="rounded-control bg-surface-subtle border border-brand-light p-3.5 space-y-2.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="text-caption uppercase tracking-wide text-txt-muted">
              Snapshot de ingredientes (inmutable)
            </h3>
            {Boolean(execution.snapshot.desglose.sub_recetas?.length) && (
              <Badge variant="sky" size="sm">
                Incluye sub-recetas
              </Badge>
            )}
          </div>
          <ul>
            {execution.snapshot.ingredientes_consolidados.map((item) => (
              <KeyValueRow
                key={item.ingrediente_id}
                label={
                  ingredientMap.get(item.ingrediente_id) ??
                  `Ingrediente #${item.ingrediente_id}`
                }
                value={`${item.cantidad_total} ${item.unidad}`}
              />
            ))}
          </ul>
          {Boolean(execution.snapshot.desglose.sub_recetas?.length) && (
            <div className="pt-2 border-t border-brand-light text-caption text-txt-muted">
              Sub-recetas incluidas:{" "}
              {execution.snapshot.desglose.sub_recetas
                ?.map((s) => `${s.nombre} (${s.cantidad_objetivo})`)
                .join(", ")}
            </div>
          )}
        </div>

        {execution.costo_snapshot && (
          <div className="rounded-control bg-brand-50 border border-brand-200 p-3.5 space-y-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="text-caption uppercase tracking-wide text-brand-700">
                Snapshot de costos (COP)
              </h3>
              <div className="flex items-center gap-1.5">
                {execution.costo_snapshot.usa_estimados && (
                  <Badge size="sm" variant="accent">
                    Estimado
                  </Badge>
                )}
                {execution.costo_snapshot.costo_incompleto && (
                  <Badge size="sm" variant="warning">
                    Faltaban precios
                  </Badge>
                )}
              </div>
            </div>
            <ul>
              <KeyValueRow
                label="Costo operativo del lote"
                value={formatCOP(execution.costo_snapshot.costo_operativo_total)}
              />
              <KeyValueRow
                label={`Costo esperado por ${execution.unidad_rendimiento}`}
                value={formatCOP(execution.costo_snapshot.costo_esperado_por_unidad)}
              />
              {execution.costo_snapshot.costo_real_por_unidad !== undefined && (
                <KeyValueRow
                  label={`Costo real por ${execution.unidad_rendimiento}`}
                  value={formatCOP(execution.costo_snapshot.costo_real_por_unidad)}
                />
              )}
              <KeyValueRow
                label={
                  execution.costo_snapshot.precio_fijado
                    ? "Precio fijado del lote"
                    : "Precio sugerido del lote"
                }
                value={formatCOP(
                  execution.costo_snapshot.precio_fijado ??
                    execution.costo_snapshot.precio_sugerido,
                )}
              />
            </ul>
          </div>
        )}

        {execution.estado === "in_progress" ? (
          <div className="space-y-3.5 pt-2 border-t border-brand-light">
            <Alert kind="info">
              Al completar esta tanda, los ingredientes consolidados (directos y
              de sub-recetas) se descontarán automáticamente de Mi Despensa.
            </Alert>
            <Field
              label={`Rendimiento real obtenido (${execution.unidad_rendimiento})`}
              htmlFor="exec-real"
            >
              <NumberInput
                id="exec-real"
                value={rendimientoReal}
                onValueChange={setRendimientoReal}
                placeholder="0"
              />
            </Field>

            <Field label="Notas de calibración / merma" htmlFor="exec-notas">
              <Textarea
                id="exec-notas"
                rows={2}
                value={notas}
                onChange={(e) => setNotas(e.target.value)}
                placeholder="Ej. Se redujo un poco la masa al hornear 5 min extra"
              />
            </Field>

            <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
              <ButtonLink
                to={`/recipes/${execution.receta_id}/steps?factor=${execution.factor}`}
                variant="secondary"
                icon={<ListOrdered className="w-4 h-4" />}
                onClick={onClose}
              >
                Seguir paso a paso
              </ButtonLink>
              <div className="flex items-center gap-2">
                <Button
                  variant="danger-outline"
                  disabled={saving}
                  onClick={() => submit("cancelled")}
                >
                  Cancelar tanda
                </Button>
                <Button
                  variant="success"
                  loading={saving}
                  onClick={() => submit("completed")}
                >
                  Completar y calibrar
                </Button>
              </div>
            </div>
          </div>
        ) : (
          <div className="space-y-2 text-small pt-2 border-t border-brand-light">
            <div className="flex items-center gap-2">
              <strong className="text-txt-main">Estado:</strong>
              <Badge variant={meta.variant}>{meta.label}</Badge>
            </div>
            {execution.rendimiento_real !== undefined && (
              <p className="text-txt-main">
                <strong>Rendimiento real:</strong>{" "}
                <span className="font-mono">
                  {execution.rendimiento_real} {execution.unidad_rendimiento}
                </span>{" "}
                {execution.varianza_pct !== undefined && (
                  <Badge
                    variant={
                      Math.abs(execution.varianza_pct) <= 5
                        ? "success"
                        : "danger"
                    }
                    className="font-mono ml-1"
                  >
                    {execution.varianza_pct > 0
                      ? `+${execution.varianza_pct}%`
                      : `${execution.varianza_pct}%`}
                  </Badge>
                )}
              </p>
            )}
            {execution.notas && (
              <p className="text-txt-muted">
                <strong className="text-txt-main">Notas:</strong> {execution.notas}
              </p>
            )}
          </div>
        )}
      </div>
    </Modal>
  );
}
