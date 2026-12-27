import { useState } from "react";
import { AlertTriangle, CheckCircle2, Info, Sparkles, TrendingUp } from "lucide-react";
import type { BreakdownItem, CostResult, MarginStatus } from "../types";
import { formatCOP, formatPct } from "../../../lib/currency";
import { Alert, Badge, SegmentedControl, type BadgeVariant } from "../../../components";
import { cn } from "../../../lib/cn";

export const marginStatusMeta: Record<
  MarginStatus,
  { label: string; variant: BadgeVariant }
> = {
  saludable: { label: "Saludable", variant: "success" },
  atencion: { label: "Bajo objetivo", variant: "warning" },
  alerta: { label: "Margen bajo", variant: "danger" },
  perdida: { label: "A pérdida", variant: "danger" },
  incompleto: { label: "Faltan precios", variant: "info" },
};

const barToneClass: Record<string, string> = {
  mint: "bg-mint-500",
  berry: "bg-berry-500",
  accent: "bg-accent-500",
  sky: "bg-sky-500",
  brand: "bg-brand-500",
  info: "bg-info",
  success: "bg-success",
  warning: "bg-warning",
  danger: "bg-danger",
};

const dotToneClass: Record<string, string> = {
  mint: "bg-mint-500",
  berry: "bg-berry-500",
  accent: "bg-accent-500",
  sky: "bg-sky-500",
  brand: "bg-brand-500",
  info: "bg-info",
  success: "bg-success",
  warning: "bg-warning",
  danger: "bg-danger",
};

interface Props {
  result: CostResult;
  compact?: boolean;
}

export function CostBreakdownVisual({ result, compact = false }: Props) {
  const hasFixed = Boolean(result.precio_fijado_eval);
  const [viewMode, setViewMode] = useState<"sugerido" | "fijado">(
    hasFixed ? "fijado" : "sugerido",
  );

  const activeView = hasFixed && viewMode === "fijado" ? "fijado" : "sugerido";
  const fixedEval = result.precio_fijado_eval;

  const activePrice =
    activeView === "fijado" && fixedEval
      ? fixedEval.precio_fijado
      : result.precio_sugerido;
  const activePricePerUnit =
    activeView === "fijado" && fixedEval
      ? fixedEval.precio_por_unidad
      : result.precio_sugerido_por_unidad;
  const activeProfit =
    activeView === "fijado" && fixedEval
      ? fixedEval.ganancia_real_cop
      : result.ganancia_sugerida_cop;
  const activeProfitPerUnit =
    activeView === "fijado" && fixedEval
      ? fixedEval.ganancia_real_por_unidad
      : result.ganancia_sugerida_por_unidad;
  const activeMarginPct =
    activeView === "fijado" && fixedEval
      ? fixedEval.margen_real_pct
      : result.margen_ganancia_efectivo_pct;
  const activeStatus =
    activeView === "fijado" && fixedEval
      ? fixedEval.estado_margen
      : result.estado_margen;
  const items: BreakdownItem[] =
    activeView === "fijado" && fixedEval
      ? fixedEval.desglose
      : result.desglose_precio_sugerido;

  const positiveTotal = items.reduce(
    (acc, item) => acc + (item.monto_cop > 0 ? item.monto_cop : 0),
    0,
  );

  const statusInfo = marginStatusMeta[activeStatus] ?? marginStatusMeta.saludable;

  return (
    <div className="space-y-4">
      {/* Alertas */}
      {result.alertas && result.alertas.length > 0 && (
        <div className="space-y-2">
          {result.alertas.map((msg, idx) => {
            const kind =
              activeStatus === "perdida" || activeStatus === "alerta"
                ? "danger"
                : result.costo_incompleto || !result.configurado
                  ? "warning"
                  : "info";
            return (
              <Alert key={idx} kind={kind}>
                {msg}
              </Alert>
            );
          })}
        </div>
      )}

      {/* Switch Sugerido vs Fijado cuando hay precio fijado o simulado */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant={statusInfo.variant} icon={activeStatus === "saludable" ? <CheckCircle2 /> : <AlertTriangle />}>
            {statusInfo.label}
          </Badge>
          {result.usa_estimados && (
            <Badge variant="accent" icon={<Sparkles />}>
              Incluye estimados
            </Badge>
          )}
          <span className="text-caption text-txt-muted">
            Lote: <strong className="font-mono text-txt-main">{result.rendimiento_esperado} {result.unidad_rendimiento}</strong>
          </span>
        </div>

        {hasFixed && (
          <SegmentedControl<"sugerido" | "fijado">
            aria-label="Ver desglose por precio"
            value={activeView}
            onChange={setViewMode}
            options={[
              {
                value: "fijado",
                label: fixedEval?.es_simulado ? "Precio simulado" : "Precio fijado",
              },
              { value: "sugerido", label: "Precio sugerido" },
            ]}
          />
        )}
      </div>

      {/* KPIs principales */}
      <div className={cn("grid gap-3", compact ? "grid-cols-2" : "grid-cols-2 lg:grid-cols-4")}>
        <div className="rounded-card border border-brand-200 bg-brand-50 p-3.5">
          <p className="text-caption text-txt-muted">
            {activeView === "fijado"
              ? fixedEval?.es_simulado
                ? "Precio simulado"
                : "Precio fijado"
              : "Precio sugerido"}
          </p>
          <p className="font-heading text-h1 font-mono tabular-nums text-brand-700 mt-1">
            {formatCOP(activePrice)}
          </p>
          <p className="text-caption text-txt-muted font-mono tabular-nums mt-0.5">
            {formatCOP(activePricePerUnit)} / {result.unidad_rendimiento}
          </p>
        </div>

        <div className="rounded-card border border-mint-200 bg-mint-50 p-3.5">
          <p className="text-caption text-txt-muted">Ganancia neta</p>
          <p
            className={cn(
              "font-heading text-h1 font-mono tabular-nums mt-1",
              activeProfit < 0 ? "text-danger" : "text-success",
            )}
          >
            {formatCOP(activeProfit)}
          </p>
          <p className="text-caption text-txt-muted font-mono tabular-nums mt-0.5">
            {formatPct(activeMarginPct)} sobre venta · {formatCOP(activeProfitPerUnit)}/u
          </p>
        </div>

        <div className="rounded-card border border-brand-light bg-surface-subtle p-3.5">
          <p className="text-caption text-txt-muted">Costo operativo total</p>
          <p className="font-heading text-h2 font-mono tabular-nums text-txt-main mt-1">
            {formatCOP(result.costo_operativo_total)}
          </p>
          <p className="text-caption text-txt-muted font-mono tabular-nums mt-0.5">
            Bruto: {formatCOP(result.costo_bruto)} · {formatCOP(result.costo_por_unidad)}/u
          </p>
        </div>

        <div className="rounded-card border border-brand-light bg-surface-subtle p-3.5">
          <p className="text-caption text-txt-muted">
            {hasFixed ? "Comparativa vs sugerido" : "Fondo crecimiento"}
          </p>
          {hasFixed && fixedEval ? (
            <>
              <p
                className={cn(
                  "font-heading text-h2 font-mono tabular-nums mt-1",
                  fixedEval.diferencia_vs_sugerido >= 0 ? "text-success" : "text-warning",
                )}
              >
                {fixedEval.diferencia_vs_sugerido >= 0 ? "+" : ""}
                {formatCOP(fixedEval.diferencia_vs_sugerido)}
              </p>
              <p className="text-caption text-txt-muted font-mono tabular-nums mt-0.5">
                Sugerido: {formatCOP(result.precio_sugerido)}
              </p>
            </>
          ) : (
            <>
              <p className="font-heading text-h2 font-mono tabular-nums text-brand-700 mt-1">
                {formatCOP(result.fondo_crecimiento_cop)}
              </p>
              <p className="text-caption text-txt-muted mt-0.5">
                {formatPct(result.parametros_aplicados.crecimiento_pct)} para reinvertir
              </p>
            </>
          )}
        </div>
      </div>

      {/* Barra apilada visual */}
      <div className="rounded-card border border-brand-light bg-surface p-4 space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <TrendingUp className="w-4 h-4 text-brand-600" aria-hidden />
            <h4 className="font-heading text-h3 text-txt-main">
              Qué se cobra y por qué
            </h4>
          </div>
          <span className="text-caption font-mono tabular-nums text-txt-muted">
            Total: {formatCOP(activePrice)}
          </span>
        </div>

        {positiveTotal > 0 ? (
          <div
            className="h-4 w-full rounded-pill bg-surface-subtle overflow-hidden flex gap-0.5 p-0.5"
            role="img"
            aria-label="Distribución porcentual del precio de venta"
          >
            {items
              .filter((item) => item.monto_cop > 0)
              .map((item) => {
                const widthPct = (item.monto_cop / positiveTotal) * 100;
                return (
                  <div
                    key={item.clave}
                    style={{ width: `${Math.max(widthPct, 1.5)}%` }}
                    title={`${item.etiqueta}: ${formatCOP(item.monto_cop)} (${formatPct(item.pct_del_precio)})`}
                    className={cn(
                      "h-full first:rounded-l-pill last:rounded-r-pill transition-all duration-300",
                      barToneClass[item.tono] ?? "bg-brand-500",
                    )}
                  />
                );
              })}
          </div>
        ) : (
          <div className="rounded-control bg-surface-subtle px-3 py-2 text-caption text-txt-muted flex items-center gap-2">
            <Info className="w-4 h-4 shrink-0" aria-hidden />
            Agrega precios a los ingredientes o un costo estimado para visualizar la distribución.
          </div>
        )}

        {/* Lista explicativa rubro por rubro */}
        <div className="divide-y divide-brand-light/70">
          {items.map((item) => (
            <div
              key={item.clave}
              className="py-2.5 flex items-start justify-between gap-3"
            >
              <div className="flex items-start gap-2.5 min-w-0">
                <span
                  className={cn(
                    "w-2.5 h-2.5 rounded-pill mt-1.5 shrink-0",
                    dotToneClass[item.tono] ?? "bg-brand-500",
                  )}
                  aria-hidden
                />
                <div className="min-w-0">
                  <p className="text-small font-medium text-txt-main">
                    {item.etiqueta}
                  </p>
                  <p className="text-caption text-txt-muted">
                    {item.explicacion}
                  </p>
                </div>
              </div>
              <div className="text-right shrink-0">
                <p
                  className={cn(
                    "text-small font-mono font-semibold tabular-nums",
                    item.monto_cop < 0 ? "text-danger" : "text-txt-main",
                  )}
                >
                  {formatCOP(item.monto_cop)}
                </p>
                <p className="text-caption font-mono tabular-nums text-txt-muted">
                  {formatPct(item.pct_del_precio)}
                </p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
