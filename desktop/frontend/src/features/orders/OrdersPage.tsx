import { useCallback, useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import {
  CalendarDays,
  ClipboardList,
  CreditCard,
  Eye,
  Pencil,
  Plus,
  ShoppingCart,
  Trash2,
  TrendingUp,
} from "lucide-react";
import { ordersApi } from "./api";
import type {
  Order,
  OrderStatus,
  PaymentMethod,
  PrefillOrderState,
  SaveOrderInput,
} from "./types";
import {
  getTodayISO,
  groupOrdersByAgenda,
  orderStatusMeta,
  paymentStatusMeta,
} from "./orderUtils";
import { OrderModal } from "./OrderModal";
import { OrderDetailModal } from "./OrderDetailModal";
import { recipesApi } from "../recipes/api";
import type { Recipe } from "../recipes/types";
import { clientsApi } from "../clients/api";
import type { Client } from "../clients/types";
import { formatCOP } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  Card,
  ConfirmDialog,
  DataTable,
  EmptyState,
  IconButton,
  PageHeader,
  SearchBar,
  SegmentedControl,
  Select,
  StatCard,
  Td,
  Tr,
  type BadgeVariant,
} from "../../components";

type ViewMode = "list" | "agenda";

export function OrdersPage() {
  const location = useLocation();
  const navigate = useNavigate();

  const [orders, setOrders] = useState<Order[]>([]);
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [clients, setClients] = useState<Client[]>([]);
  const [view, setView] = useState<ViewMode>("list");
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Order | null>(null);
  const [prefill, setPrefill] = useState<PrefillOrderState | null>(null);
  const [selected, setSelected] = useState<Order | null>(null);
  const [toDelete, setToDelete] = useState<Order | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [ordList, recList, clientList] = await Promise.all([
        ordersApi.list(),
        recipesApi.list(),
        clientsApi.list(),
      ]);
      setOrders(ordList);
      setRecipes(recList);
      setClients(clientList);
      setSelected((prev) =>
        prev ? ordList.find((o) => o.id === prev.id) ?? null : null,
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error cargando pedidos");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  // Si venimos del Cotizador con prefillOrder en location.state, abrir el modal listo.
  useEffect(() => {
    const state = location.state as { prefillOrder?: PrefillOrderState } | null;
    if (state?.prefillOrder) {
      setEditing(null);
      setPrefill(state.prefillOrder);
      setModalOpen(true);
      navigate(location.pathname, { replace: true, state: null });
    }
  }, [location.state, location.pathname, navigate]);

  const handleSave = async (
    data: SaveOrderInput,
    imageAction?: { upload?: File | null; remove?: boolean },
  ) => {
    const saved = editing
      ? await ordersApi.update(editing.id, data)
      : await ordersApi.create(data);

    if (imageAction?.upload) {
      await ordersApi.uploadImage(saved.id, imageAction.upload);
    } else if (editing && imageAction?.remove && editing.imagen_referencia_url) {
      await ordersApi.deleteImage(saved.id);
    }

    await load();
  };

  const handleDelete = async () => {
    if (!toDelete) return;
    setDeleting(true);
    try {
      await ordersApi.remove(toDelete.id);
      setToDelete(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo eliminar");
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  const handleChangeStatus = async (id: number, estado: OrderStatus) => {
    const updated = await ordersApi.updateStatus(id, estado);
    setSelected(updated);
    await load();
  };

  const handleAddPayment = async (
    orderId: number,
    data: {
      monto_cop: number;
      metodo: PaymentMethod;
      referencia: string;
      notas: string;
    },
  ) => {
    const updated = await ordersApi.addPayment(orderId, data);
    setSelected(updated);
    await load();
  };

  const handleDeletePayment = async (orderId: number, paymentId: number) => {
    const updated = await ordersApi.deletePayment(orderId, paymentId);
    setSelected(updated);
    await load();
  };

  const handleStartProduction = async (orderId: number, itemId: number) => {
    const updated = await ordersApi.startItemProduction(orderId, itemId);
    setSelected(updated);
    await load();
  };

  const todayISO = getTodayISO();
  const agenda = useMemo(
    () => groupOrdersByAgenda(orders, todayISO),
    [orders, todayISO],
  );

  const stats = useMemo(() => {
    const active = orders.filter(
      (o) => o.estado !== "entregado" && o.estado !== "cancelado",
    );
    const next7 =
      agenda.atrasados.length +
      agenda.hoy.length +
      agenda.manana.length +
      agenda.proximos7Dias.length;
    const saldoPorCobrar = active.reduce(
      (acc, o) => acc + (o.saldo_pendiente_cop || 0),
      0,
    );
    const ventasActivas = active.reduce((acc, o) => acc + (o.total_cop || 0), 0);
    return {
      activeCount: active.length,
      next7,
      saldoPorCobrar,
      ventasActivas,
    };
  }, [orders, agenda]);

  const filtered = useMemo(() => {
    return orders.filter((o) => {
      if (statusFilter && o.estado !== statusFilter) return false;
      if (search) {
        const q = search.toLowerCase();
        const hit =
          o.codigo.toLowerCase().includes(q) ||
          o.cliente_nombre.toLowerCase().includes(q) ||
          (o.tematica ?? "").toLowerCase().includes(q);
        if (!hit) return false;
      }
      return true;
    });
  }, [orders, statusFilter, search]);

  const agendaSections: {
    key: keyof typeof agenda;
    title: string;
    variant: BadgeVariant;
  }[] = [
    { key: "atrasados", title: "Atrasados", variant: "danger" },
    { key: "hoy", title: "Para hoy", variant: "warning" },
    { key: "manana", title: "Para mañana", variant: "sky" },
    { key: "proximos7Dias", title: "Próximos 7 días", variant: "brand" },
    { key: "masAdelante", title: "Más adelante", variant: "subtle" },
    { key: "sinFecha", title: "Sin fecha definida", variant: "subtle" },
  ];

  return (
    <div className="space-y-6">
      <PageHeader
        title="Pedidos y Entregas"
        subtitle="Gestiona encargos, abonos en COP, agenda semanal y producción"
        actions={
          <div className="flex flex-wrap items-center gap-2.5">
            <SegmentedControl<ViewMode>
              aria-label="Vista de pedidos"
              value={view}
              onChange={setView}
              options={[
                {
                  value: "list",
                  label: (
                    <>
                      <ClipboardList className="w-4 h-4" /> Pedidos
                    </>
                  ),
                },
                {
                  value: "agenda",
                  label: (
                    <>
                      <CalendarDays className="w-4 h-4" /> Agenda
                    </>
                  ),
                },
              ]}
            />
            <Button
              variant="secondary"
              icon={<ShoppingCart className="w-4 h-4" />}
              onClick={() => navigate("/shopping")}
            >
              Lista de compras
            </Button>
            <Button
              icon={<Plus className="w-4 h-4" />}
              onClick={() => {
                setEditing(null);
                setPrefill(null);
                setModalOpen(true);
              }}
            >
              Nuevo pedido
            </Button>
          </div>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          to="/orders"
          icon={<ClipboardList />}
          value={stats.activeCount}
          label="Pedidos activos"
          tone="brand"
        />
        <StatCard
          to="/orders"
          icon={<CalendarDays />}
          value={stats.next7}
          label="Entregas próximos 7 días"
          tone="sky"
        />
        <StatCard
          to="/orders"
          icon={<CreditCard />}
          value={formatCOP(stats.saldoPorCobrar)}
          label="Saldo por cobrar"
          tone="cream"
        />
        <StatCard
          to="/orders"
          icon={<TrendingUp />}
          value={formatCOP(stats.ventasActivas)}
          label="Ventas en curso"
          tone="mint"
        />
      </div>

      {view === "list" ? (
        <div className="space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <SearchBar
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Buscar por cliente, código o temática..."
              aria-label="Buscar pedido"
              className="max-w-sm"
            />
            <Select
              aria-label="Filtrar por estado"
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="w-auto min-w-44"
            >
              <option value="">Todos los estados</option>
              <option value="cotizado">Cotizado</option>
              <option value="confirmado">Confirmado</option>
              <option value="en_produccion">En producción</option>
              <option value="listo">Listo</option>
              <option value="entregado">Entregado</option>
              <option value="cancelado">Cancelado</option>
            </Select>
          </div>

          <DataTable
            headers={[
              { label: "Pedido" },
              { label: "Entrega" },
              { label: "Estado" },
              { label: "Total / Saldo" },
              { label: "Pago" },
              { label: "Acciones", align: "right" },
            ]}
            loading={loading}
            isEmpty={filtered.length === 0}
            emptyContent={
              <EmptyState
                icon={<ClipboardList />}
                title="No hay pedidos registrados"
                description="Crea un pedido nuevo o convierte una cotización desde la sección de Costos."
                action={
                  <Button
                    icon={<Plus className="w-4 h-4" />}
                    onClick={() => {
                      setEditing(null);
                      setPrefill(null);
                      setModalOpen(true);
                    }}
                  >
                    Nuevo pedido
                  </Button>
                }
              />
            }
          >
            {filtered.map((o) => {
              const st = orderStatusMeta[o.estado];
              const pay = paymentStatusMeta[o.estado_pago];
              return (
                <Tr key={o.id}>
                  <Td>
                    <div className="space-y-0.5">
                      <div className="flex items-center gap-2">
                        <span className="font-mono text-caption text-brand-700 font-semibold">
                          {o.codigo}
                        </span>
                        <span className="font-medium text-txt-main">
                          {o.cliente_nombre}
                        </span>
                      </div>
                      <p className="text-caption text-txt-muted truncate max-w-xs">
                        {o.items.map((it) => it.nombre).join(", ")}
                        {o.tematica ? ` · ${o.tematica}` : ""}
                      </p>
                    </div>
                  </Td>
                  <Td className="font-mono text-small">
                    {o.fecha_entrega ? (
                      <div>
                        <span className="text-txt-main">{o.fecha_entrega}</span>
                        {o.hora_entrega && (
                          <span className="block text-caption text-txt-muted">
                            {o.hora_entrega} ·{" "}
                            {o.tipo_entrega === "domicilio"
                              ? "Domicilio"
                              : "Recoge"}
                          </span>
                        )}
                      </div>
                    ) : (
                      <span className="text-txt-light">Sin fecha</span>
                    )}
                  </Td>
                  <Td>
                    <Badge size="sm" variant={st.variant}>
                      {st.label}
                    </Badge>
                  </Td>
                  <Td className="font-mono text-small tabular-nums">
                    <span className="font-semibold text-txt-main block">
                      {formatCOP(o.total_cop)}
                    </span>
                    {o.saldo_pendiente_cop > 0 && (
                      <span className="text-caption text-warning">
                        Saldo: {formatCOP(o.saldo_pendiente_cop)}
                      </span>
                    )}
                  </Td>
                  <Td>
                    <Badge size="sm" variant={pay.variant}>
                      {pay.label}
                    </Badge>
                  </Td>
                  <Td className="text-right">
                    <div className="inline-flex items-center gap-1">
                      <IconButton
                        size="sm"
                        aria-label={`Ver detalle de ${o.codigo}`}
                        title="Ver detalle y abonos"
                        onClick={() => setSelected(o)}
                      >
                        <Eye className="w-4 h-4" />
                      </IconButton>
                      <IconButton
                        size="sm"
                        aria-label={`Editar ${o.codigo}`}
                        title="Editar"
                        onClick={() => {
                          setEditing(o);
                          setPrefill(null);
                          setModalOpen(true);
                        }}
                      >
                        <Pencil className="w-4 h-4" />
                      </IconButton>
                      <IconButton
                        size="sm"
                        variant="danger"
                        aria-label={`Eliminar ${o.codigo}`}
                        title="Eliminar"
                        onClick={() => setToDelete(o)}
                      >
                        <Trash2 className="w-4 h-4" />
                      </IconButton>
                    </div>
                  </Td>
                </Tr>
              );
            })}
          </DataTable>
        </div>
      ) : (
        <div className="space-y-5">
          {agendaSections.every((s) => agenda[s.key].length === 0) ? (
            <EmptyState
              icon={<CalendarDays />}
              title="Tu agenda está libre"
              description="No tienes pedidos activos pendientes de entrega."
            />
          ) : (
            agendaSections.map((sec) => {
              const list = agenda[sec.key];
              if (list.length === 0) return null;
              return (
                <div key={sec.key} className="space-y-2.5">
                  <div className="flex items-center gap-2">
                    <Badge variant={sec.variant}>{sec.title}</Badge>
                    <span className="text-caption text-txt-muted">
                      {list.length} pedido{list.length === 1 ? "" : "s"}
                    </span>
                  </div>
                  <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-3">
                    {list.map((o) => {
                      const st = orderStatusMeta[o.estado];
                      const pay = paymentStatusMeta[o.estado_pago];
                      return (
                        <button
                          key={o.id}
                          type="button"
                          onClick={() => setSelected(o)}
                          className="text-left w-full"
                        >
                          <Card className="space-y-2.5 hover-lift cursor-pointer h-full">
                            <div className="flex items-start justify-between gap-2">
                              <div className="min-w-0">
                                <span className="font-mono text-caption text-brand-700 font-semibold">
                                  {o.codigo}
                                </span>
                                <h4 className="font-heading text-h3 text-txt-main truncate">
                                  {o.cliente_nombre}
                                </h4>
                              </div>
                              <Badge size="sm" variant={st.variant}>
                                {st.label}
                              </Badge>
                            </div>
                            <p className="text-caption text-txt-muted truncate">
                              {o.items.map((it) => `${it.nombre} (${it.cantidad})`).join(" + ")}
                            </p>
                            <div className="flex items-center justify-between text-caption pt-2 border-t border-brand-light">
                              <span className="font-mono text-txt-muted">
                                {o.fecha_entrega || "Sin fecha"}
                                {o.hora_entrega ? ` · ${o.hora_entrega}` : ""}
                              </span>
                              <div className="flex items-center gap-1.5">
                                <Badge size="sm" variant={pay.variant}>
                                  {o.saldo_pendiente_cop > 0
                                    ? `Saldo ${formatCOP(o.saldo_pendiente_cop)}`
                                    : "Pagado"}
                                </Badge>
                              </div>
                            </div>
                          </Card>
                        </button>
                      );
                    })}
                  </div>
                </div>
              );
            })
          )}
        </div>
      )}

      <OrderModal
        open={modalOpen}
        initial={editing}
        prefill={prefill}
        recipes={recipes}
        clients={clients}
        onClose={() => {
          setModalOpen(false);
          setEditing(null);
          setPrefill(null);
        }}
        onSave={handleSave}
      />

      <OrderDetailModal
        order={selected}
        onClose={() => setSelected(null)}
        onEdit={(o) => {
          setSelected(null);
          setEditing(o);
          setPrefill(null);
          setModalOpen(true);
        }}
        onChangeStatus={handleChangeStatus}
        onAddPayment={handleAddPayment}
        onDeletePayment={handleDeletePayment}
        onStartProduction={handleStartProduction}
      />

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar pedido"
        message={
          <>
            ¿Seguro que deseas eliminar el pedido{" "}
            <strong>
              {toDelete?.codigo} ({toDelete?.cliente_nombre})
            </strong>
            ? Se eliminarán también sus abonos registrados.
          </>
        }
        loading={deleting}
        onConfirm={handleDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
