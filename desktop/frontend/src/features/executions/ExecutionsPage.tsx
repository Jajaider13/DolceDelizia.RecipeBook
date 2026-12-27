import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { CirclePlay, Eye, Package, X } from "lucide-react";
import { ingredientsApi } from "../ingredients/api";
import type { Ingredient } from "../ingredients/types";
import { executionsApi } from "./api";
import type { Execution, StockDeduction } from "./types";
import { FinishExecutionModal } from "./FinishExecutionModal";
import { executionStatusMeta } from "../../lib/executionStatus";
import { formatCOP } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  Card,
  DataTable,
  EmptyState,
  IconButton,
  PageHeader,
  Select,
  Td,
  Tr,
} from "../../components";

export function ExecutionsPage() {
  const [executions, setExecutions] = useState<Execution[]>([]);
  const [ingredients, setIngredients] = useState<Ingredient[]>([]);
  const [estado, setEstado] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Execution | null>(null);
  const [lastDeduction, setLastDeduction] = useState<{
    executionId: number;
    recipeName: string;
    items: StockDeduction[];
  } | null>(null);

  const ingredientMap = useMemo(() => {
    const map = new Map<number, string>();
    ingredients.forEach((i) => map.set(i.id, i.nombre));
    return map;
  }, [ingredients]);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const [exs, ings] = await Promise.all([
        executionsApi.list({ estado: estado || undefined }),
        ingredientsApi.list(),
      ]);
      setExecutions(exs);
      setIngredients(ings);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error cargando producción",
      );
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, [estado]);

  const handleFinish = async (
    id: number,
    payload: {
      estado: "completed" | "cancelled";
      rendimiento_real?: number;
      notas?: string;
    },
  ) => {
    const finished = await executionsApi.finish(id, payload);
    if (
      finished.estado === "completed" &&
      finished.stock_deductions &&
      finished.stock_deductions.length > 0
    ) {
      setLastDeduction({
        executionId: finished.id,
        recipeName: finished.snapshot.nombre,
        items: finished.stock_deductions,
      });
    }
    await load();
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Producción"
        subtitle="Historial de tandas y calibración de mermas"
        actions={
          <Select
            aria-label="Filtrar por estado"
            value={estado}
            onChange={(e) => setEstado(e.target.value)}
            className="w-auto min-w-44"
          >
            <option value="">Todos los estados</option>
            <option value="in_progress">En progreso</option>
            <option value="completed">Completadas</option>
            <option value="cancelled">Canceladas</option>
          </Select>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      {lastDeduction && (
        <Card tone="mint" className="space-y-3">
          <div className="flex items-start justify-between gap-3">
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex items-center justify-center w-8 h-8 rounded-control bg-mint-200/80 text-mint-700 shrink-0">
                <Package className="w-4 h-4" aria-hidden />
              </span>
              <div className="min-w-0">
                <p className="font-heading text-h3 text-txt-main">
                  Stock actualizado en Mi Despensa · Tanda #{lastDeduction.executionId} ({lastDeduction.recipeName})
                </p>
                <p className="text-caption text-txt-muted">
                  Se descontaron los insumos utilizados (directos y sub-recetas).{" "}
                  <Link
                    to="/pantry"
                    className="text-brand-700 font-medium hover:underline"
                  >
                    Ver Mi Despensa →
                  </Link>
                </p>
              </div>
            </div>
            <IconButton
              size="sm"
              aria-label="Cerrar resumen de stock"
              onClick={() => setLastDeduction(null)}
            >
              <X className="w-4 h-4" />
            </IconButton>
          </div>

          <div className="flex flex-wrap gap-2">
            {lastDeduction.items.map((item) => (
              <Badge
                key={item.ingrediente_id}
                size="sm"
                variant={
                  item.estado === "deducted"
                    ? "success"
                    : item.estado === "partial"
                      ? "warning"
                      : item.estado === "incompatible_unit"
                        ? "info"
                        : "danger"
                }
              >
                {item.nombre}:{" "}
                {item.estado === "deducted"
                  ? `-${item.descontado} ${item.unidad}`
                  : item.estado === "partial"
                    ? `-${item.descontado} / ${item.requerido} ${item.unidad}`
                    : item.estado === "incompatible_unit"
                      ? item.detalle || "Unidad distinta"
                      : "Sin stock en despensa"}
              </Badge>
            ))}
          </div>
        </Card>
      )}

      <DataTable
        headers={[
          { label: "ID" },
          { label: "Receta" },
          { label: "Estado" },
          { label: "Esperado / Real" },
          { label: "Costo lote / u" },
          { label: "Varianza" },
          { label: "Detalle", align: "right" },
        ]}
        loading={loading}
        isEmpty={executions.length === 0}
        emptyContent={
          <EmptyState
            icon={<CirclePlay />}
            title="No hay tandas registradas"
            description="Escala una receta e inicia una producción para verla aquí."
          />
        }
      >
        {executions.map((ex) => {
          const meta = executionStatusMeta[ex.estado];
          const varianceOk = Math.abs(ex.varianza_pct ?? 0) <= 5;
          return (
            <Tr key={ex.id}>
              <Td className="text-txt-muted font-mono text-small">#{ex.id}</Td>
              <Td className="font-medium text-txt-main">{ex.snapshot.nombre}</Td>
              <Td>
                <Badge variant={meta.variant}>{meta.label}</Badge>
              </Td>
              <Td className="font-mono text-small text-txt-main">
                {ex.rendimiento_esperado} {ex.unidad_rendimiento}
                {ex.rendimiento_real !== undefined && ` → ${ex.rendimiento_real}`}
              </Td>
              <Td className="font-mono text-small tabular-nums">
                {ex.costo_snapshot ? (
                  <div>
                    <span className="text-txt-main font-medium">
                      {formatCOP(ex.costo_snapshot.costo_operativo_total)}
                    </span>
                    <span className="block text-caption text-txt-muted">
                      {formatCOP(ex.costo_snapshot.costo_esperado_por_unidad)}/u
                      {ex.costo_snapshot.costo_real_por_unidad !== undefined && (
                        <>
                          {" "}
                          →{" "}
                          <strong className="text-brand-700">
                            {formatCOP(ex.costo_snapshot.costo_real_por_unidad)}/u
                          </strong>
                        </>
                      )}
                    </span>
                  </div>
                ) : (
                  <span className="text-txt-light">—</span>
                )}
              </Td>
              <Td>
                {ex.varianza_pct !== undefined ? (
                  <Badge
                    variant={varianceOk ? "success" : "danger"}
                    className="font-mono"
                  >
                    {ex.varianza_pct > 0
                      ? `+${ex.varianza_pct}%`
                      : `${ex.varianza_pct}%`}
                  </Badge>
                ) : (
                  <span className="text-txt-light">—</span>
                )}
              </Td>
              <Td className="text-right">
                <Button
                  size="sm"
                  variant={ex.estado === "in_progress" ? "primary" : "secondary"}
                  icon={<Eye className="w-3.5 h-3.5" />}
                  onClick={() => setSelected(ex)}
                >
                  {ex.estado === "in_progress" ? "Cerrar" : "Ver"}
                </Button>
              </Td>
            </Tr>
          );
        })}
      </DataTable>

      <FinishExecutionModal
        execution={selected}
        ingredientMap={ingredientMap}
        onClose={() => setSelected(null)}
        onFinish={handleFinish}
      />
    </div>
  );
}
