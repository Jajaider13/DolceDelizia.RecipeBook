import { useCallback, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  AlertTriangle,
  Cake,
  Check,
  ClipboardList,
  Copy,
  Eye,
  Heart,
  Pencil,
  Plus,
  Trash2,
  Users,
} from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  ConfirmDialog,
  DataTable,
  EmptyState,
  IconButton,
  PageHeader,
  SearchBar,
  SegmentedControl,
  Skeleton,
  StatCard,
  Td,
  Tr,
} from "../../components";
import { formatCOP } from "../../lib/currency";
import { clientsApi } from "./api";
import { ClientDetailModal } from "./ClientDetailModal";
import { ClientModal } from "./ClientModal";
import {
  buildReminderWhatsAppText,
  formatDaysUntilLabel,
  formatSpecialDate,
} from "./clientUtils";
import type {
  Client,
  ClientDetail,
  SaveClientInput,
  UpcomingReminder,
} from "./types";

type ClientFilter = "all" | "allergies" | "upcoming";

export function ClientsPage() {
  const navigate = useNavigate();

  const [clients, setClients] = useState<Client[]>([]);
  const [reminders, setReminders] = useState<UpcomingReminder[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState<ClientFilter>("all");

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Client | null>(null);
  const [detail, setDetail] = useState<ClientDetail | null>(null);
  const [toDelete, setToDelete] = useState<Client | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [copiedId, setCopiedId] = useState<number | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [list, rems] = await Promise.all([
        clientsApi.list(),
        clientsApi.getReminders(30),
      ]);
      setClients(list);
      setReminders(rems);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error cargando clientes");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const upcomingClientIds = useMemo(
    () => new Set(reminders.map((r) => r.cliente_id)),
    [reminders],
  );

  const stats = useMemo(() => {
    const withAllergies = clients.filter((c) => Boolean(c.alergias?.trim())).length;
    const recurring = clients.filter((c) => c.total_pedidos >= 2).length;
    return {
      total: clients.length,
      withAllergies,
      upcomingCount: reminders.length,
      recurring,
    };
  }, [clients, reminders]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return clients.filter((c) => {
      if (filter === "allergies" && !c.alergias?.trim()) return false;
      if (filter === "upcoming" && !upcomingClientIds.has(c.id)) return false;
      if (q) {
        const hay = [
          c.nombre,
          c.telefono,
          c.instagram,
          c.alergias,
          c.gustos,
          c.notas,
        ]
          .filter(Boolean)
          .join(" ")
          .toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }, [clients, search, filter, upcomingClientIds]);

  const handleOpenDetail = async (id: number) => {
    try {
      const d = await clientsApi.getById(id);
      setDetail(d);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo abrir el cliente",
      );
    }
  };

  const handleSave = async (data: SaveClientInput) => {
    if (editing) {
      await clientsApi.update(editing.id, data);
    } else {
      await clientsApi.create(data);
    }
    await load();
  };

  const handleDelete = async () => {
    if (!toDelete) return;
    setDeleting(true);
    try {
      await clientsApi.remove(toDelete.id);
      setToDelete(null);
      if (detail?.id === toDelete.id) setDetail(null);
      await load();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo eliminar el cliente",
      );
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  const handleCreateOrderForClient = (c: Client) => {
    navigate("/orders", {
      state: {
        prefillOrder: {
          cliente_id: c.id,
          cliente_nombre: c.nombre,
          cliente_telefono: c.telefono ?? "",
          direccion_entrega: c.direccion ?? "",
          items: [],
        },
      },
    });
  };

  const handleCopyReminder = async (rem: UpcomingReminder) => {
    try {
      await navigator.clipboard.writeText(buildReminderWhatsAppText(rem));
      setCopiedId(rem.fecha_id);
      window.setTimeout(() => setCopiedId(null), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Clientes"
        subtitle="Directorio con alergias, gustos favoritos, historial de pedidos y fechas especiales"
        actions={
          <Button
            icon={<Plus className="w-4 h-4" />}
            onClick={() => {
              setEditing(null);
              setModalOpen(true);
            }}
          >
            Nuevo cliente
          </Button>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          to="/clients"
          icon={<Users />}
          value={loading ? "—" : stats.total}
          label="Clientes registrados"
          tone="brand"
        />
        <StatCard
          to="/clients"
          icon={<AlertTriangle />}
          value={loading ? "—" : stats.withAllergies}
          label="Con alergias"
          tone="cream"
        />
        <StatCard
          to="/clients"
          icon={<Cake />}
          value={loading ? "—" : stats.upcomingCount}
          label="Fechas próximos 30d"
          tone="sky"
        />
        <StatCard
          to="/clients"
          icon={<Heart />}
          value={loading ? "—" : stats.recurring}
          label="Clientes recurrentes"
          tone="mint"
        />
      </div>

      {/* Recordatorios próximos */}
      {reminders.length > 0 && (
        <Card className="space-y-3">
          <CardHeader
            title="Próximos cumpleaños y fechas especiales (30 días)"
            icon={<Cake />}
            iconTone="berry"
            action={<Badge variant="brand">{reminders.length}</Badge>}
          />
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {reminders.map((rem) => (
              <div
                key={rem.fecha_id}
                className="p-3 rounded-control bg-surface-subtle border border-border flex flex-wrap items-center justify-between gap-3"
              >
                <div className="min-w-0 space-y-0.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-medium text-txt-main">
                      {rem.cliente_nombre}
                    </span>
                    <Badge
                      size="sm"
                      variant={rem.dias_restantes <= 3 ? "warning" : "brand"}
                    >
                      {formatDaysUntilLabel(rem.dias_restantes)}
                    </Badge>
                  </div>
                  <div className="text-caption text-txt-muted">
                    {rem.etiqueta} · {formatSpecialDate(rem.mes, rem.dia)}
                    {rem.anios_cumple ? ` (${rem.anios_cumple} años)` : ""}
                  </div>
                </div>

                <Button
                  size="sm"
                  variant={copiedId === rem.fecha_id ? "mint" : "secondary"}
                  icon={
                    copiedId === rem.fecha_id ? (
                      <Check className="w-3.5 h-3.5" />
                    ) : (
                      <Copy className="w-3.5 h-3.5" />
                    )
                  }
                  onClick={() => handleCopyReminder(rem)}
                >
                  {copiedId === rem.fecha_id ? "¡Copiado!" : "WhatsApp"}
                </Button>
              </div>
            ))}
          </div>
        </Card>
      )}

      {/* Filtros */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="w-full sm:w-80">
          <SearchBar
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Buscar por nombre, teléfono, alergia o gusto..."
            aria-label="Buscar cliente"
          />
        </div>

        <SegmentedControl<ClientFilter>
          aria-label="Filtrar clientes"
          value={filter}
          onChange={setFilter}
          options={[
            { value: "all", label: "Todos" },
            { value: "allergies", label: "Con alergias" },
            { value: "upcoming", label: "Fechas próximas" },
          ]}
        />
      </div>

      {/* Tabla de clientes */}
      {loading ? (
        <Skeleton className="h-64 rounded-card" />
      ) : filtered.length === 0 ? (
        <EmptyState
          icon={<Users />}
          title="Sin clientes para mostrar"
          description="Registra tus clientes frecuentes para recordar sus alergias, gustos y fechas especiales."
          action={
            <Button
              icon={<Plus className="w-4 h-4" />}
              onClick={() => {
                setEditing(null);
                setModalOpen(true);
              }}
            >
              Crear primer cliente
            </Button>
          }
        />
      ) : (
        <DataTable
          headers={[
            { label: "Cliente" },
            { label: "Alergias y gustos" },
            { label: "Fechas especiales" },
            { label: "Pedidos" },
            { label: "Total comprado", align: "right" },
            { label: "", align: "right" },
          ]}
        >
          {filtered.map((c) => (
            <Tr key={c.id}>
              <Td>
                <div className="space-y-0.5">
                  <button
                    type="button"
                    onClick={() => handleOpenDetail(c.id)}
                    className="font-medium text-txt-main hover:text-brand-700 transition-colors cursor-pointer text-left"
                  >
                    {c.nombre}
                  </button>
                  <div className="text-caption text-txt-muted">
                    {[c.telefono, c.instagram].filter(Boolean).join(" · ") ||
                      "Sin contacto"}
                  </div>
                </div>
              </Td>
              <Td>
                <div className="space-y-1 max-w-xs">
                  {c.alergias && (
                    <Badge size="sm" variant="warning">
                      <AlertTriangle className="w-3 h-3 mr-1 inline" />
                      {c.alergias}
                    </Badge>
                  )}
                  {c.gustos && (
                    <div className="text-caption text-txt-muted truncate">
                      {c.gustos}
                    </div>
                  )}
                  {!c.alergias && !c.gustos && (
                    <span className="text-caption text-txt-light">—</span>
                  )}
                </div>
              </Td>
              <Td>
                {c.fechas_especiales.length === 0 ? (
                  <span className="text-caption text-txt-light">—</span>
                ) : (
                  <div className="flex flex-wrap gap-1">
                    {c.fechas_especiales.slice(0, 2).map((d, i) => (
                      <Badge key={d.id ?? i} size="sm" variant="subtle">
                        {d.etiqueta}: {formatSpecialDate(d.mes, d.dia)}
                      </Badge>
                    ))}
                    {c.fechas_especiales.length > 2 && (
                      <Badge size="sm" variant="subtle">
                        +{c.fechas_especiales.length - 2}
                      </Badge>
                    )}
                  </div>
                )}
              </Td>
              <Td className="font-mono tabular-nums">{c.total_pedidos}</Td>
              <Td className="font-mono tabular-nums text-right font-semibold text-brand-700">
                {formatCOP(c.total_comprado_cop)}
              </Td>
              <Td className="text-right">
                <div className="inline-flex items-center gap-1">
                  <IconButton
                    aria-label={`Ver ficha de ${c.nombre}`}
                    variant="ghost"
                    onClick={() => handleOpenDetail(c.id)}
                  >
                    <Eye className="w-4 h-4" />
                  </IconButton>
                  <IconButton
                    aria-label={`Crear pedido para ${c.nombre}`}
                    variant="ghost"
                    onClick={() => handleCreateOrderForClient(c)}
                  >
                    <ClipboardList className="w-4 h-4 text-mint-700" />
                  </IconButton>
                  <IconButton
                    aria-label={`Editar ${c.nombre}`}
                    variant="ghost"
                    onClick={() => {
                      setEditing(c);
                      setModalOpen(true);
                    }}
                  >
                    <Pencil className="w-4 h-4" />
                  </IconButton>
                  <IconButton
                    aria-label={`Eliminar ${c.nombre}`}
                    variant="ghost"
                    onClick={() => setToDelete(c)}
                  >
                    <Trash2 className="w-4 h-4 text-danger" />
                  </IconButton>
                </div>
              </Td>
            </Tr>
          ))}
        </DataTable>
      )}

      <ClientModal
        open={modalOpen}
        initial={editing}
        onClose={() => setModalOpen(false)}
        onSave={handleSave}
      />

      <ClientDetailModal
        client={detail}
        onClose={() => setDetail(null)}
        onEdit={(c) => {
          setDetail(null);
          setEditing(c);
          setModalOpen(true);
        }}
        onCreateOrder={(c) => {
          setDetail(null);
          handleCreateOrderForClient(c);
        }}
      />

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="¿Eliminar cliente?"
        message={`Se eliminará la ficha de "${toDelete?.nombre ?? ""}". Sus pedidos históricos se conservarán intactos.`}
        confirmLabel="Eliminar"
        loading={deleting}
        onConfirm={handleDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
