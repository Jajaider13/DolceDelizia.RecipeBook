import { useCallback, useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  Check,
  CheckCircle2,
  ClipboardList,
  Copy,
  Package,
  Plus,
  ShoppingCart,
  Trash2,
} from "lucide-react";
import { shoppingApi } from "./api";
import type {
  PurchaseInput,
  RecipeTarget,
  ShoppingItem,
  ShoppingListResult,
} from "./types";
import {
  buildShoppingWhatsAppText,
  computeShoppingProgress,
} from "./shoppingUtils";
import { PurchaseConfirmModal } from "./PurchaseConfirmModal";
import { ordersApi } from "../orders/api";
import type { Order } from "../orders/types";
import { getTodayISO, groupOrdersByAgenda } from "../orders/orderUtils";
import { recipesApi } from "../recipes/api";
import type { Recipe } from "../recipes/types";
import { formatCOP } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  EmptyState,
  IconButton,
  NumberInput,
  PageHeader,
  Select,
  Skeleton,
} from "../../components";

export function ShoppingPage() {
  const [orders, setOrders] = useState<Order[]>([]);
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [selectedOrderIds, setSelectedOrderIds] = useState<number[]>([]);
  const [extraRecipes, setExtraRecipes] = useState<RecipeTarget[]>([]);
  const [includeLowStock, setIncludeLowStock] = useState(true);

  const [result, setResult] = useState<ShoppingListResult | null>(null);
  const [purchasedKeys, setPurchasedKeys] = useState<Set<string>>(new Set());
  const [buyingItem, setBuyingItem] = useState<ShoppingItem | null>(null);
  const [loading, setLoading] = useState(true);
  const [generating, setGenerating] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const activeOrders = useMemo(
    () =>
      orders.filter((o) => o.estado !== "entregado" && o.estado !== "cancelado"),
    [orders],
  );

  // Cargar pedidos y recetas iniciales
  useEffect(() => {
    setLoading(true);
    setError(null);
    Promise.all([ordersApi.list(), recipesApi.list()])
      .then(([ordList, recList]) => {
        setOrders(ordList);
        setRecipes(recList);
        const agenda = groupOrdersByAgenda(ordList, getTodayISO());
        const next7 = [
          ...agenda.atrasados,
          ...agenda.hoy,
          ...agenda.manana,
          ...agenda.proximos7Dias,
        ];
        setSelectedOrderIds(next7.map((o) => o.id));
      })
      .catch((err) =>
        setError(err instanceof Error ? err.message : "Error cargando datos"),
      )
      .finally(() => setLoading(false));
  }, []);

  const refreshList = useCallback(async () => {
    setGenerating(true);
    setError(null);
    try {
      const res = await shoppingApi.generate({
        order_ids: selectedOrderIds,
        recipes: extraRecipes.filter((r) => r.receta_id > 0),
        include_low_stock: includeLowStock,
      });
      setResult(res);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Error generando lista de compras",
      );
    } finally {
      setGenerating(false);
    }
  }, [selectedOrderIds, extraRecipes, includeLowStock]);

  useEffect(() => {
    if (!loading) {
      refreshList();
    }
  }, [loading, refreshList]);

  const toggleOrder = (id: number) => {
    setSelectedOrderIds((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
    );
  };

  const selectNext7Days = () => {
    const agenda = groupOrdersByAgenda(orders, getTodayISO());
    setSelectedOrderIds([
      ...agenda.atrasados.map((o) => o.id),
      ...agenda.hoy.map((o) => o.id),
      ...agenda.manana.map((o) => o.id),
      ...agenda.proximos7Dias.map((o) => o.id),
    ]);
  };

  const addExtraRecipe = () => {
    const first = recipes[0];
    if (!first) return;
    setExtraRecipes((prev) => [...prev, { receta_id: first.id, factor: 1 }]);
  };

  const handleConfirmPurchase = async (payload: PurchaseInput) => {
    if (!buyingItem) return;
    const res = await shoppingApi.recordPurchase(payload);
    setPurchasedKeys((prev) => new Set(prev).add(buyingItem.key));
    setFeedback(
      `Se sumaron ${payload.cantidad_comprada} ${payload.unidad} de ${payload.nombre} a Mi Despensa${res.price_updated ? " y se actualizó su precio en el catálogo" : ""}.`,
    );
    await refreshList();
  };

  const progress = useMemo(
    () => computeShoppingProgress(result?.items ?? [], purchasedKeys),
    [result, purchasedKeys],
  );

  const handleCopyWhatsApp = async () => {
    if (!result) return;
    try {
      await navigator.clipboard.writeText(
        buildShoppingWhatsAppText(result, purchasedKeys),
      );
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  if (loading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-12 w-72" />
        <Skeleton className="h-64 rounded-card" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Lista de Compras Inteligente"
        subtitle="Consolida tus pedidos y recetas, resta lo que hay en Mi Despensa y calcula paquetes en COP"
        actions={
          <Button
            variant={copied ? "mint" : "primary"}
            icon={
              copied ? (
                <Check className="w-4 h-4" />
              ) : (
                <Copy className="w-4 h-4" />
              )
            }
            disabled={!result || progress.pendingCount === 0}
            onClick={handleCopyWhatsApp}
          >
            {copied ? "¡Copiada!" : "Copiar para WhatsApp"}
          </Button>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}
      {feedback && <Alert kind="success">{feedback}</Alert>}

      {/* KPIs */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <Card className="flex items-center justify-between">
          <div>
            <p className="text-caption text-txt-muted">Insumos por comprar</p>
            <p className="font-heading text-title font-mono text-txt-main">
              {progress.pendingCount}
            </p>
          </div>
          <Badge variant={progress.pendingCount === 0 ? "success" : "brand"}>
            {progress.boughtCount} comprados
          </Badge>
        </Card>

        <Card className="flex items-center justify-between">
          <div>
            <p className="text-caption text-txt-muted">Presupuesto estimado</p>
            <p className="font-heading text-title font-mono tabular-nums text-brand-700">
              {formatCOP(progress.remainingBudgetCOP)}
            </p>
          </div>
          <span className="text-caption text-txt-muted font-mono">COP</span>
        </Card>

        <Card className="flex items-center justify-between">
          <div>
            <p className="text-caption text-txt-muted">Sin precio configurado</p>
            <p className="font-heading text-title font-mono text-txt-main">
              {result?.items_sin_precio ?? 0}
            </p>
          </div>
          {(result?.items_sin_precio ?? 0) > 0 ? (
            <Badge variant="warning" icon={<AlertTriangle />}>
              Completar
            </Badge>
          ) : (
            <Badge variant="success" icon={<CheckCircle2 />}>
              Completo
            </Badge>
          )}
        </Card>
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-12 gap-6 items-start">
        {/* Columna izquierda: selección de fuentes */}
        <div className="xl:col-span-4 space-y-5">
          <Card className="space-y-3">
            <CardHeader
              title="Pedidos activos"
              icon={<ClipboardList />}
              iconTone="berry"
            />
            <div className="flex flex-wrap gap-1.5">
              <Button size="sm" variant="secondary" onClick={selectNext7Days}>
                Próximos 7 días
              </Button>
              <Button
                size="sm"
                variant="secondary"
                onClick={() =>
                  setSelectedOrderIds(activeOrders.map((o) => o.id))
                }
              >
                Todos ({activeOrders.length})
              </Button>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setSelectedOrderIds([])}
              >
                Ninguno
              </Button>
            </div>

            {activeOrders.length === 0 ? (
              <p className="text-caption text-txt-muted">
                No tienes pedidos activos en este momento.
              </p>
            ) : (
              <div className="space-y-2 max-h-64 overflow-y-auto pr-1">
                {activeOrders.map((o) => {
                  const checked = selectedOrderIds.includes(o.id);
                  return (
                    <label
                      key={o.id}
                      className="flex items-start gap-2.5 rounded-control border border-brand-light bg-surface-subtle/60 p-2.5 cursor-pointer hover:bg-brand-50 transition-colors"
                    >
                      <input
                        type="checkbox"
                        checked={checked}
                        onChange={() => toggleOrder(o.id)}
                        className="accent-brand-600 mt-0.5"
                      />
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-mono text-caption text-brand-700 font-semibold">
                            {o.codigo}
                          </span>
                          <span className="font-mono text-caption text-txt-muted">
                            {o.fecha_entrega || "Sin fecha"}
                          </span>
                        </div>
                        <p className="text-small font-medium text-txt-main truncate">
                          {o.cliente_nombre}
                        </p>
                      </div>
                    </label>
                  );
                })}
              </div>
            )}
          </Card>

          <Card className="space-y-3">
            <CardHeader
              title="Recetas adicionales"
              icon={<Plus />}
              iconTone="mint"
              action={
                <Button
                  size="sm"
                  variant="mint"
                  icon={<Plus className="w-3.5 h-3.5" />}
                  disabled={recipes.length === 0}
                  onClick={addExtraRecipe}
                >
                  Agregar
                </Button>
              }
            />
            {extraRecipes.length === 0 ? (
              <p className="text-caption text-txt-muted">
                Opcional: suma recetas sueltas para hornear fuera de pedidos.
              </p>
            ) : (
              <div className="space-y-2">
                {extraRecipes.map((rt, idx) => (
                  <div key={idx} className="flex items-center gap-2">
                    <Select
                      aria-label="Receta adicional"
                      value={rt.receta_id}
                      onChange={(e) =>
                        setExtraRecipes((prev) =>
                          prev.map((row, i) =>
                            i === idx
                              ? { ...row, receta_id: Number(e.target.value) }
                              : row,
                          ),
                        )
                      }
                    >
                      {recipes.map((r) => (
                        <option key={r.id} value={r.id}>
                          {r.nombre}
                        </option>
                      ))}
                    </Select>
                    <div className="w-20 shrink-0">
                      <NumberInput
                        aria-label="Factor"
                        value={rt.factor ?? 1}
                        onValueChange={(v) =>
                          setExtraRecipes((prev) =>
                            prev.map((row, i) =>
                              i === idx ? { ...row, factor: v ?? 1 } : row,
                            ),
                          )
                        }
                      />
                    </div>
                    <IconButton
                      size="sm"
                      variant="danger"
                      aria-label="Quitar receta"
                      onClick={() =>
                        setExtraRecipes((prev) =>
                          prev.filter((_, i) => i !== idx),
                        )
                      }
                    >
                      <Trash2 className="w-4 h-4" />
                    </IconButton>
                  </div>
                ))}
              </div>
            )}
          </Card>

          <Card>
            <label className="flex items-start gap-2.5 cursor-pointer">
              <input
                type="checkbox"
                checked={includeLowStock}
                onChange={(e) => setIncludeLowStock(e.target.checked)}
                className="accent-brand-600 mt-0.5"
              />
              <div>
                <span className="text-small font-medium text-txt-main block">
                  Incluir stock bajo de Mi Despensa
                </span>
                <span className="text-caption text-txt-muted">
                  Añade automáticamente los insumos que estén por debajo de su punto de reorden.
                </span>
              </div>
            </label>
          </Card>
        </div>

        {/* Columna derecha: lista consolidada */}
        <div className="xl:col-span-8">
          <Card className="space-y-4">
            <CardHeader
              title="Insumos consolidados para comprar"
              icon={<ShoppingCart />}
              iconTone="default"
              action={
                generating ? (
                  <Badge size="sm" variant="subtle">
                    Recalculando...
                  </Badge>
                ) : undefined
              }
            />

            {!result || result.items.length === 0 ? (
              <EmptyState
                icon={<Package />}
                title="¡Todo cubierto en Mi Despensa!"
                description="No hay faltantes para los pedidos, recetas y alertas de stock seleccionados."
              />
            ) : (
              <div className="divide-y divide-brand-light/70">
                {result.items.map((it) => {
                  const bought = purchasedKeys.has(it.key);
                  return (
                    <div
                      key={it.key}
                      className="py-3.5 flex flex-wrap items-center justify-between gap-3"
                    >
                      <div className="space-y-1 min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span
                            className={
                              bought
                                ? "font-medium text-txt-muted line-through"
                                : "font-medium text-txt-main"
                            }
                          >
                            {it.nombre}
                          </span>
                          {it.origenes.map((orig) => (
                            <Badge
                              key={orig}
                              size="sm"
                              variant={
                                orig === "stock_bajo"
                                  ? "warning"
                                  : orig === "pedidos"
                                    ? "berry"
                                    : "mint"
                              }
                            >
                              {orig === "stock_bajo"
                                ? "Stock bajo"
                                : orig === "pedidos"
                                  ? "Pedidos"
                                  : "Recetas"}
                            </Badge>
                          ))}
                          {it.proveedor && (
                            <span className="text-caption text-txt-muted">
                              · {it.proveedor}
                            </span>
                          )}
                        </div>

                        <div className="flex flex-wrap items-center gap-3 text-caption text-txt-muted font-mono tabular-nums">
                          <span>
                            Necesitas: {it.requerido} {it.unidad_base}
                          </span>
                          <span>
                            Tienes: {it.en_despensa} {it.unidad_base}
                          </span>
                          <span className="text-warning font-semibold">
                            Faltan: {it.faltante} {it.unidad_base}
                          </span>
                        </div>

                        {it.nota_despensa && (
                          <p className="text-caption text-info">
                            {it.nota_despensa}
                          </p>
                        )}
                      </div>

                      <div className="flex flex-wrap items-center gap-3 shrink-0">
                        <div className="text-right">
                          {it.tiene_presentacion && it.paquetes_sugeridos ? (
                            <Badge variant="brand" size="sm">
                              Comprar {it.paquetes_sugeridos} ×{" "}
                              {it.cantidad_compra_unit} {it.unidad_compra}
                            </Badge>
                          ) : (
                            <Badge variant="subtle" size="sm">
                              {it.faltante} {it.unidad_base}
                            </Badge>
                          )}
                          <p className="font-mono text-small font-semibold text-txt-main tabular-nums mt-1">
                            {it.sin_precio
                              ? "Sin precio"
                              : formatCOP(it.costo_estimado_cop)}
                          </p>
                        </div>

                        {bought ? (
                          <Badge variant="success" icon={<CheckCircle2 />}>
                            Comprado
                          </Badge>
                        ) : (
                          <Button
                            size="sm"
                            variant="success"
                            icon={<Check className="w-3.5 h-3.5" />}
                            onClick={() => setBuyingItem(it)}
                          >
                            Comprado
                          </Button>
                        )}
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </Card>
        </div>
      </div>

      <PurchaseConfirmModal
        item={buyingItem}
        onClose={() => setBuyingItem(null)}
        onConfirm={handleConfirmPurchase}
      />
    </div>
  );
}
