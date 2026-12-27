import { useEffect, useState } from "react";
import { History, TrendingDown, TrendingUp } from "lucide-react";
import { ingredientsApi } from "./api";
import type { Ingredient, PriceHistoryEntry } from "./types";
import { formatCOP, formatPct, formatUnitCOP } from "../../lib/currency";
import { Alert, Badge, EmptyState, Modal, Skeleton } from "../../components";

interface Props {
  ingredient: Ingredient | null;
  onClose: () => void;
}

export function IngredientPriceHistoryModal({ ingredient, onClose }: Props) {
  const [entries, setEntries] = useState<PriceHistoryEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!ingredient) return;
    setLoading(true);
    setError(null);
    ingredientsApi
      .getPriceHistory(ingredient.id)
      .then(setEntries)
      .catch((err) =>
        setError(
          err instanceof Error ? err.message : "Error cargando historial",
        ),
      )
      .finally(() => setLoading(false));
  }, [ingredient]);

  return (
    <Modal
      open={Boolean(ingredient)}
      title={ingredient ? `Historial de precios · ${ingredient.nombre}` : ""}
      subtitle="Registro automático de cambios de precio en COP"
      onClose={onClose}
      size="lg"
    >
      <div className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        {loading ? (
          <div className="space-y-2">
            <Skeleton className="h-12 rounded-control" />
            <Skeleton className="h-12 rounded-control" />
          </div>
        ) : entries.length === 0 ? (
          <EmptyState
            icon={<History />}
            title="Sin registros de precio"
            description="Guarda un precio o costo estimado en este ingrediente para empezar a registrar su historial."
          />
        ) : (
          <div className="divide-y divide-brand-light rounded-card border border-brand-light bg-surface overflow-hidden">
            {entries.map((entry) => {
              const dateLabel = new Date(entry.registrado_at).toLocaleDateString(
                "es-CO",
                { year: "numeric", month: "short", day: "numeric" },
              );
              return (
                <div
                  key={entry.id}
                  className="p-3.5 flex flex-wrap items-center justify-between gap-3"
                >
                  <div className="space-y-0.5 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono font-semibold text-small text-txt-main tabular-nums">
                        {formatUnitCOP(
                          entry.costo_por_unidad_base,
                          ingredient?.unidad_base ?? "g",
                        )}
                      </span>
                      {entry.es_estimado && (
                        <Badge size="sm" variant="accent">
                          Estimado
                        </Badge>
                      )}
                      {entry.variacion_pct != null && entry.variacion_pct !== 0 && (
                        <Badge
                          size="sm"
                          variant={entry.variacion_pct > 0 ? "danger" : "success"}
                          icon={
                            entry.variacion_pct > 0 ? (
                              <TrendingUp />
                            ) : (
                              <TrendingDown />
                            )
                          }
                        >
                          {entry.variacion_pct > 0 ? "+" : ""}
                          {formatPct(entry.variacion_pct)}
                        </Badge>
                      )}
                    </div>
                    <p className="text-caption text-txt-muted">
                      {!entry.es_estimado && entry.precio_compra > 0
                        ? `${formatCOP(entry.precio_compra)} por ${entry.cantidad_compra} ${entry.unidad_compra}${entry.merma_pct > 0 ? ` · merma ${entry.merma_pct}%` : ""}`
                        : "Costo unitario estimado"}
                      {entry.proveedor ? ` · ${entry.proveedor}` : ""}
                    </p>
                    {entry.notas && (
                      <p className="text-caption text-txt-light italic">
                        “{entry.notas}”
                      </p>
                    )}
                  </div>
                  <span className="text-caption text-txt-muted font-mono shrink-0">
                    {dateLabel}
                  </span>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </Modal>
  );
}
