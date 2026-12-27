import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  BarChart3,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  CreditCard,
  PiggyBank,
  Plus,
  Receipt,
  Target,
  Trash2,
  TrendingDown,
  TrendingUp,
  Wallet,
} from "lucide-react";
import { financeApi } from "./api";
import type { Expense, ExpenseCategory, MonthlySummary } from "./types";
import {
  expenseCategoryMeta,
  formatMonthLabel,
  getCurrentMonthISO,
  getTodayISO,
  shiftMonth,
} from "./financeUtils";
import { paymentMethodLabels } from "../orders/orderUtils";
import type { PaymentMethod } from "../orders/types";
import { formatCOP, formatPct } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  ConfirmDialog,
  DataTable,
  EmptyState,
  Field,
  IconButton,
  Input,
  NumberInput,
  PageHeader,
  ProgressBar,
  Select,
  Skeleton,
  StatCard,
  Td,
  Tr,
} from "../../components";

export function FinancePage() {
  const [month, setMonth] = useState<string>(getCurrentMonthISO());
  const [summary, setSummary] = useState<MonthlySummary | null>(null);
  const [expenses, setExpenses] = useState<Expense[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Nuevo gasto form
  const [fecha, setFecha] = useState<string>(getTodayISO());
  const [concepto, setConcepto] = useState("");
  const [categoria, setCategoria] = useState<ExpenseCategory>("insumos");
  const [monto, setMonto] = useState<number | undefined>(undefined);
  const [esFijo, setEsFijo] = useState(false);
  const [notas, setNotas] = useState("");
  const [saving, setSaving] = useState(false);

  const [toDelete, setToDelete] = useState<Expense | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [sum, expList] = await Promise.all([
        financeApi.getSummary(month),
        financeApi.listExpenses(month),
      ]);
      setSummary(sum);
      setExpenses(expList);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error cargando finanzas del mes",
      );
    } finally {
      setLoading(false);
    }
  }, [month]);

  useEffect(() => {
    load();
  }, [load]);

  const handleCreateExpense = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!concepto.trim() || !monto || monto <= 0) {
      setError("Ingresa un concepto y un monto en COP mayor a 0.");
      return;
    }
    setError(null);
    setSaving(true);
    try {
      await financeApi.createExpense({
        fecha,
        concepto: concepto.trim(),
        categoria,
        monto_cop: monto,
        es_fijo: esFijo,
        notas: notas.trim(),
      });
      setConcepto("");
      setMonto(undefined);
      setEsFijo(false);
      setNotas("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error guardando gasto");
    } finally {
      setSaving(false);
    }
  };

  const handleConfirmDelete = async () => {
    if (!toDelete) return;
    setDeleting(true);
    try {
      await financeApi.deleteExpense(toDelete.id);
      setToDelete(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo eliminar");
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  const maxTrendValue = useMemo(() => {
    if (!summary) return 1;
    const m = summary.tendencia_6m.reduce(
      (acc, pt) => Math.max(acc, pt.ingresos_cobrados_cop, pt.gastos_cop),
      0,
    );
    return m > 0 ? m : 1;
  }, [summary]);

  if (loading && !summary) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-12 w-72" />
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <Skeleton className="h-24 rounded-card" />
          <Skeleton className="h-24 rounded-card" />
          <Skeleton className="h-24 rounded-card" />
          <Skeleton className="h-24 rounded-card" />
        </div>
        <Skeleton className="h-64 rounded-card" />
      </div>
    );
  }

  const eq = summary?.punto_equilibrio;
  const gf = summary?.fondo_crecimiento;

  return (
    <div className="space-y-6">
      <PageHeader
        title="Finanzas"
        subtitle="Resumen mensual en COP, punto de equilibrio, fondo de crecimiento y gastos"
        actions={
          <div className="inline-flex items-center gap-1.5 rounded-control border border-brand-light bg-surface px-2 py-1">
            <IconButton
              size="sm"
              aria-label="Mes anterior"
              onClick={() => setMonth((m) => shiftMonth(m, -1))}
            >
              <ChevronLeft className="w-4 h-4" />
            </IconButton>
            <span className="font-heading text-small font-semibold text-txt-main min-w-36 text-center">
              {formatMonthLabel(month)}
            </span>
            <IconButton
              size="sm"
              aria-label="Mes siguiente"
              onClick={() => setMonth((m) => shiftMonth(m, 1))}
            >
              <ChevronRight className="w-4 h-4" />
            </IconButton>
          </div>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      {summary && (
        <>
          {/* 4 KPIs principales */}
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <StatCard
              to="/orders"
              icon={<Wallet />}
              value={formatCOP(summary.ingresos_cobrados_cop)}
              label="Cobrado en caja (mes)"
              tone="mint"
            />
            <StatCard
              to="/orders"
              icon={<TrendingUp />}
              value={formatCOP(summary.ventas_totales_cop)}
              label={`Ventas (${summary.cantidad_pedidos} pedidos)`}
              tone="brand"
            />
            <StatCard
              to="/finance"
              icon={<TrendingDown />}
              value={formatCOP(summary.gastos_totales_cop)}
              label="Gastos registrados"
              tone="cream"
            />
            <StatCard
              to="/finance"
              icon={<BarChart3 />}
              value={formatCOP(summary.flujo_neto_caja_cop)}
              label="Flujo neto de caja"
              tone="sky"
            />
          </div>

          {/* Punto de equilibrio + Fondo de crecimiento */}
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            <Card className="lg:col-span-7 space-y-4">
              <CardHeader
                title="Punto de Equilibrio del Mes"
                icon={<Target />}
                iconTone="default"
                action={
                  eq?.alcanzado ? (
                    <Badge variant="success" icon={<CheckCircle2 />}>
                      ¡Alcanzado!
                    </Badge>
                  ) : (
                    <Badge variant="brand">
                      {formatPct(eq?.progreso_pct ?? 0)} cubierto
                    </Badge>
                  )
                }
              />

              {eq && eq.gastos_fijos_objetivo_cop > 0 && eq.ventas_equilibrio_cop > 0 ? (
                <div className="space-y-4">
                  <ProgressBar
                    value={eq.progreso_pct}
                    tone={eq.alcanzado ? "success" : "brand"}
                  />

                  <div className="grid grid-cols-2 sm:grid-cols-3 gap-3">
                    <div className="rounded-control bg-surface-subtle border border-brand-light p-3">
                      <span className="text-caption text-txt-muted block">
                        Gastos fijos meta
                      </span>
                      <span className="font-heading text-h3 font-mono tabular-nums text-txt-main">
                        {formatCOP(eq.gastos_fijos_objetivo_cop)}
                      </span>
                    </div>
                    <div className="rounded-control bg-brand-50 border border-brand-200 p-3">
                      <span className="text-caption text-txt-muted block">
                        Ventas equilibrio
                      </span>
                      <span className="font-heading text-h3 font-mono tabular-nums text-brand-700">
                        {formatCOP(eq.ventas_equilibrio_cop)}
                      </span>
                      {eq.pedidos_equilibrio > 0 && (
                        <span className="block text-caption text-txt-muted font-mono">
                          ≈ {eq.pedidos_equilibrio} pedidos
                        </span>
                      )}
                    </div>
                    <div className="rounded-control bg-mint-50 border border-mint-200 p-3">
                      <span className="text-caption text-txt-muted block">
                        {eq.alcanzado ? "Superávit" : "Falta por vender"}
                      </span>
                      <span className="font-heading text-h3 font-mono tabular-nums text-success">
                        {eq.alcanzado
                          ? formatCOP(
                              summary.ventas_totales_cop - eq.ventas_equilibrio_cop,
                            )
                          : formatCOP(eq.faltante_cop)}
                      </span>
                    </div>
                  </div>

                  <p className="text-caption text-txt-muted">
                    Calculado con margen de contribución de{" "}
                    <strong className="font-mono text-txt-main">
                      {formatPct(eq.margen_contribucion_pct)}
                    </strong>{" "}
                    y gastos fijos tomados de{" "}
                    <strong className="text-txt-main">
                      {eq.fuente_gastos_fijos === "registrados"
                        ? "tus gastos fijos registrados este mes"
                        : "tu Configuración de Costos"}
                    </strong>
                    .
                  </p>
                </div>
              ) : (
                <Alert kind="info">
                  Registra tus gastos fijos del mes (o configúralos en{" "}
                  <Link to="/costs?tab=config" className="underline font-medium">
                    Costos → Configuración
                  </Link>
                  ) para calcular tu punto de equilibrio automáticamente.
                </Alert>
              )}
            </Card>

            <Card tone="tint" className="lg:col-span-5 space-y-4">
              <CardHeader
                title="Fondo de Crecimiento"
                icon={<PiggyBank />}
                iconTone="tint"
                action={
                  <Badge variant="brand" className="font-mono">
                    {formatPct(gf?.crecimiento_pct ?? 0)}
                  </Badge>
                }
              />

              {gf && (
                <div className="space-y-3 text-small">
                  <div className="rounded-control bg-surface border border-brand-light p-3.5">
                    <span className="text-caption text-txt-muted block">
                      Disponible estimado para reinvertir
                    </span>
                    <span className="font-heading text-title font-mono tabular-nums text-brand-700">
                      {formatCOP(gf.disponible_estimado_cop)}
                    </span>
                  </div>

                  <div className="flex justify-between">
                    <span className="text-txt-muted">Apartado este mes</span>
                    <span className="font-mono tabular-nums font-medium text-txt-main">
                      {formatCOP(gf.aportado_mes_cop)}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-txt-muted">Acumulado histórico</span>
                    <span className="font-mono tabular-nums font-medium text-txt-main">
                      {formatCOP(gf.aportado_total_cop)}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-txt-muted">
                      Invertido en equipos / moldes
                    </span>
                    <span className="font-mono tabular-nums font-medium text-berry-700">
                      -{formatCOP(gf.invertido_equipos_total_cop)}
                    </span>
                  </div>
                </div>
              )}
            </Card>
          </div>

          {/* Cobros por método + Tendencia 6 meses */}
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            <Card className="lg:col-span-5 space-y-3">
              <CardHeader
                title="Ingresos cobrados por método"
                icon={<CreditCard />}
                iconTone="mint"
              />
              {Object.keys(summary.por_metodo || {}).length === 0 ? (
                <p className="text-caption text-txt-muted">
                  Sin abonos o pagos registrados en {formatMonthLabel(month)}.
                </p>
              ) : (
                <div className="divide-y divide-brand-light/70">
                  {Object.entries(summary.por_metodo).map(([met, val]) => (
                    <div
                      key={met}
                      className="py-2 flex items-center justify-between text-small"
                    >
                      <Badge size="sm" variant="brand">
                        {paymentMethodLabels[met as PaymentMethod] ?? met}
                      </Badge>
                      <span className="font-mono font-semibold tabular-nums text-txt-main">
                        {formatCOP(val)}
                      </span>
                    </div>
                  ))}
                </div>
              )}
              {summary.saldo_por_cobrar_mes_cop > 0 && (
                <p className="text-caption text-warning pt-2 border-t border-brand-light">
                  Saldo pendiente por cobrar de pedidos de este mes:{" "}
                  <strong className="font-mono">
                    {formatCOP(summary.saldo_por_cobrar_mes_cop)}
                  </strong>
                </p>
              )}
            </Card>

            <Card className="lg:col-span-7 space-y-4">
              <CardHeader
                title="Tendencia últimos 6 meses (Ingresos vs. Gastos)"
                icon={<BarChart3 />}
                iconTone="sky"
              />
              <div className="grid grid-cols-6 gap-2 items-end h-40 pt-4">
                {summary.tendencia_6m.map((pt) => {
                  const incH = Math.max(
                    4,
                    Math.round((pt.ingresos_cobrados_cop / maxTrendValue) * 100),
                  );
                  const expH = Math.max(
                    4,
                    Math.round((pt.gastos_cop / maxTrendValue) * 100),
                  );
                  return (
                    <div
                      key={pt.month}
                      className="flex flex-col items-center gap-1.5 h-full justify-end"
                    >
                      <div className="flex items-end gap-1 h-28 w-full justify-center">
                        <div
                          style={{ height: `${incH}%` }}
                          title={`Ingresos ${pt.month}: ${formatCOP(pt.ingresos_cobrados_cop)}`}
                          className="w-3.5 rounded-t-badge bg-mint-500 transition-all"
                        />
                        <div
                          style={{ height: `${expH}%` }}
                          title={`Gastos ${pt.month}: ${formatCOP(pt.gastos_cop)}`}
                          className="w-3.5 rounded-t-badge bg-berry-500 transition-all"
                        />
                      </div>
                      <span className="text-caption font-mono text-txt-muted">
                        {pt.month.slice(5)}
                      </span>
                    </div>
                  );
                })}
              </div>
              <div className="flex items-center gap-4 text-caption text-txt-muted">
                <span className="inline-flex items-center gap-1.5">
                  <span className="w-2.5 h-2.5 rounded-pill bg-mint-500" />
                  Ingresos cobrados
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <span className="w-2.5 h-2.5 rounded-pill bg-berry-500" />
                  Gastos registrados
                </span>
              </div>
            </Card>
          </div>

          {/* Libro de gastos del mes */}
          <Card className="space-y-4">
            <CardHeader
              title={`Libro de gastos · ${formatMonthLabel(month)}`}
              icon={<Receipt />}
              iconTone="berry"
            />

            <form
              onSubmit={handleCreateExpense}
              className="rounded-control border border-brand-light bg-surface-subtle/60 p-3.5 space-y-3"
            >
              <div className="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-end">
                <Field label="Fecha" htmlFor="exp-fecha" className="sm:col-span-2">
                  <Input
                    id="exp-fecha"
                    type="date"
                    required
                    value={fecha}
                    onChange={(e) => setFecha(e.target.value)}
                  />
                </Field>
                <Field label="Concepto" htmlFor="exp-conc" className="sm:col-span-4">
                  <Input
                    id="exp-conc"
                    required
                    value={concepto}
                    onChange={(e) => setConcepto(e.target.value)}
                    placeholder="Ej. Recibo gas, Cajas x20, Molde 22cm..."
                  />
                </Field>
                <Field label="Categoría" htmlFor="exp-cat" className="sm:col-span-2">
                  <Select
                    id="exp-cat"
                    value={categoria}
                    onChange={(e) =>
                      setCategoria(e.target.value as ExpenseCategory)
                    }
                  >
                    {(Object.keys(expenseCategoryMeta) as ExpenseCategory[]).map(
                      (c) => (
                        <option key={c} value={c}>
                          {expenseCategoryMeta[c].label}
                        </option>
                      ),
                    )}
                  </Select>
                </Field>
                <Field label="Monto (COP)" htmlFor="exp-monto" className="sm:col-span-2">
                  <NumberInput
                    id="exp-monto"
                    required
                    value={monto}
                    onValueChange={setMonto}
                    placeholder="0"
                  />
                </Field>
                <div className="sm:col-span-2">
                  <Button
                    type="submit"
                    fullWidth
                    icon={<Plus className="w-4 h-4" />}
                    loading={saving}
                  >
                    Registrar
                  </Button>
                </div>
              </div>

              <div className="flex flex-wrap items-center justify-between gap-3">
                <label className="inline-flex items-center gap-2 text-caption text-txt-main cursor-pointer">
                  <input
                    type="checkbox"
                    checked={esFijo}
                    onChange={(e) => setEsFijo(e.target.checked)}
                    className="accent-brand-600"
                  />
                  <span>Es un gasto fijo mensual (arriendo, luz, internet...)</span>
                </label>

                <div className="w-full sm:w-64">
                  <Input
                    aria-label="Notas del gasto"
                    value={notas}
                    onChange={(e) => setNotas(e.target.value)}
                    placeholder="Nota opcional..."
                  />
                </div>
              </div>
            </form>

            <DataTable
              headers={[
                { label: "Fecha" },
                { label: "Concepto" },
                { label: "Categoría" },
                { label: "Tipo" },
                { label: "Monto", align: "right" },
                { label: "", align: "right" },
              ]}
              isEmpty={expenses.length === 0}
              emptyContent={
                <EmptyState
                  icon={<Receipt />}
                  title="Sin gastos registrados este mes"
                  description="Registra tus compras, servicios o equipos arriba para ver tu flujo real de caja."
                />
              }
            >
              {expenses.map((e) => {
                const catMeta =
                  expenseCategoryMeta[e.categoria] ?? expenseCategoryMeta.otros;
                return (
                  <Tr key={e.id}>
                    <Td className="font-mono text-small text-txt-muted">
                      {e.fecha}
                    </Td>
                    <Td>
                      <span className="font-medium text-txt-main block">
                        {e.concepto}
                      </span>
                      {e.notas && (
                        <span className="text-caption text-txt-muted">
                          {e.notas}
                        </span>
                      )}
                    </Td>
                    <Td>
                      <Badge size="sm" variant={catMeta.variant}>
                        {catMeta.label}
                      </Badge>
                    </Td>
                    <Td>
                      <Badge size="sm" variant={e.es_fijo ? "brand" : "subtle"}>
                        {e.es_fijo ? "Fijo" : "Variable"}
                      </Badge>
                    </Td>
                    <Td className="text-right font-mono font-semibold text-txt-main tabular-nums">
                      {formatCOP(e.monto_cop)}
                    </Td>
                    <Td className="text-right">
                      <IconButton
                        size="sm"
                        variant="danger"
                        aria-label={`Eliminar gasto ${e.concepto}`}
                        onClick={() => setToDelete(e)}
                      >
                        <Trash2 className="w-4 h-4" />
                      </IconButton>
                    </Td>
                  </Tr>
                );
              })}
            </DataTable>
          </Card>
        </>
      )}

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar gasto"
        message={
          <>
            ¿Eliminar el gasto <strong>{toDelete?.concepto}</strong> (
            {formatCOP(toDelete?.monto_cop)})?
          </>
        }
        loading={deleting}
        onConfirm={handleConfirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
