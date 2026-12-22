import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  BookOpen,
  Calendar,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Columns3,
  List,
  Pencil,
  Plus,
  Trash2,
} from "lucide-react";
import { recipesApi } from "../recipes/api";
import type { Recipe } from "../recipes/types";
import { upcomingApi } from "./api";
import { UpcomingModal } from "./UpcomingModal";
import type {
  CreateUpcomingInput,
  UpcomingCreation,
  UpcomingStatus,
  UpdateUpcomingInput,
} from "./types";
import {
  Alert,
  Badge,
  Button,
  Card,
  ConfirmDialog,
  EmptyState,
  IconButton,
  PageHeader,
  SearchBar,
  SegmentedControl,
  Select,
  Skeleton,
  type BadgeVariant,
} from "../../components";

export const upcomingStatusMeta: Record<
  UpcomingStatus,
  { label: string; badge: BadgeVariant; columnTitle: string }
> = {
  idea: { label: "Idea", badge: "subtle", columnTitle: "Ideas" },
  planificado: {
    label: "Planificado",
    badge: "sky",
    columnTitle: "Planificadas",
  },
  en_proceso: {
    label: "En proceso",
    badge: "warning",
    columnTitle: "En proceso",
  },
  completado: {
    label: "Completado",
    badge: "success",
    columnTitle: "Completadas",
  },
};

const statusOrder: UpcomingStatus[] = [
  "idea",
  "planificado",
  "en_proceso",
  "completado",
];

function formatTargetDate(
  ymd?: string,
): { text: string; overdue: boolean } | null {
  if (!ymd) return null;
  const parts = ymd.split("-").map(Number);
  if (parts.length !== 3 || parts.some(Number.isNaN)) return null;
  const target = new Date(parts[0], parts[1] - 1, parts[2]);
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  const text = target.toLocaleDateString("es-ES", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
  return { text, overdue: target < today };
}

export function UpcomingPage() {
  const [items, setItems] = useState<UpcomingCreation[]>([]);
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [search, setSearch] = useState("");
  const [view, setView] = useState<"board" | "list">("board");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [modalDefaultStatus, setModalDefaultStatus] =
    useState<UpcomingStatus>("idea");
  const [editing, setEditing] = useState<UpcomingCreation | null>(null);
  const [toDelete, setToDelete] = useState<UpcomingCreation | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const [upList, recList] = await Promise.all([
        upcomingApi.list(),
        recipesApi.list(),
      ]);
      setItems(upList);
      setRecipes(recList);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Error cargando próximas creaciones",
      );
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return items;
    return items.filter(
      (item) =>
        item.titulo.toLowerCase().includes(q) ||
        (item.descripcion ?? "").toLowerCase().includes(q) ||
        (item.receta_nombre ?? "").toLowerCase().includes(q) ||
        (item.etiquetas ?? []).some((t) => t.toLowerCase().includes(q)),
    );
  }, [items, search]);

  const byStatus = useMemo(() => {
    const map: Record<UpcomingStatus, UpcomingCreation[]> = {
      idea: [],
      planificado: [],
      en_proceso: [],
      completado: [],
    };
    for (const item of filtered) {
      map[item.estado].push(item);
    }
    return map;
  }, [filtered]);

  const chronological = useMemo(() => {
    return [...filtered].sort((a, b) => {
      if (a.fecha_objetivo && b.fecha_objetivo) {
        return a.fecha_objetivo.localeCompare(b.fecha_objetivo);
      }
      if (a.fecha_objetivo) return -1;
      if (b.fecha_objetivo) return 1;
      return a.titulo.localeCompare(b.titulo);
    });
  }, [filtered]);

  const openNewInStatus = (status: UpcomingStatus) => {
    setEditing(null);
    setModalDefaultStatus(status);
    setModalOpen(true);
  };

  const handleSave = async (
    input: CreateUpcomingInput | UpdateUpcomingInput,
  ) => {
    if (editing) {
      await upcomingApi.update(editing.id, input as UpdateUpcomingInput);
    } else {
      await upcomingApi.create(input as CreateUpcomingInput);
    }
    await load();
  };

  const handleQuickStatus = async (
    item: UpcomingCreation,
    nextStatus: UpcomingStatus,
  ) => {
    setError(null);
    try {
      await upcomingApi.update(item.id, { estado: nextStatus });
      await load();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo cambiar el estado",
      );
    }
  };

  const confirmDelete = async () => {
    if (!toDelete) return;
    setError(null);
    setDeleting(true);
    try {
      await upcomingApi.remove(toDelete.id);
      setToDelete(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo eliminar");
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Próximas Creaciones"
        subtitle="Organiza tus futuros postres desde la idea hasta la entrega"
        actions={
          <Button
            icon={<Plus className="w-4 h-4" />}
            onClick={() => openNewInStatus("idea")}
          >
            Nueva creación
          </Button>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="flex flex-wrap items-center gap-3">
        <SearchBar
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Buscar por título, receta o etiqueta..."
          aria-label="Buscar próximas creaciones"
          className="w-full sm:w-72"
        />

        <SegmentedControl<"board" | "list">
          aria-label="Vista de próximas creaciones"
          value={view}
          onChange={setView}
          options={[
            {
              value: "board",
              label: (
                <>
                  <Columns3 className="w-3.5 h-3.5" /> Tablero
                </>
              ),
            },
            {
              value: "list",
              label: (
                <>
                  <List className="w-3.5 h-3.5" /> Agenda
                </>
              ),
            },
          ]}
        />
      </div>

      {loading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
          {[0, 1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-64 w-full rounded-card" />
          ))}
        </div>
      ) : view === "board" ? (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4 items-start">
          {statusOrder.map((status, colIdx) => {
            const meta = upcomingStatusMeta[status];
            const colItems = byStatus[status];
            const prevStatus = colIdx > 0 ? statusOrder[colIdx - 1] : null;
            const nextStatus =
              colIdx < statusOrder.length - 1 ? statusOrder[colIdx + 1] : null;

            return (
              <section
                key={status}
                className="rounded-card border border-brand-light bg-surface/70 backdrop-blur-xs p-3.5 space-y-3"
              >
                <div className="flex items-center justify-between gap-2 pb-2 border-b border-brand-light">
                  <div className="flex items-center gap-2 min-w-0">
                    <Badge variant={meta.badge} size="sm">
                      {meta.columnTitle}
                    </Badge>
                    <span className="text-caption font-mono text-txt-muted">
                      {colItems.length}
                    </span>
                  </div>
                  <IconButton
                    size="sm"
                    aria-label={`Agregar creación en ${meta.columnTitle}`}
                    title={`Agregar en ${meta.columnTitle}`}
                    onClick={() => openNewInStatus(status)}
                  >
                    <Plus className="w-4 h-4" />
                  </IconButton>
                </div>

                {colItems.length === 0 ? (
                  <div className="rounded-control border border-dashed border-brand-light/80 px-3 py-6 text-center text-caption text-txt-light">
                    Sin creaciones aquí
                  </div>
                ) : (
                  <div className="space-y-3">
                    {colItems.map((item) => {
                      const dateInfo = formatTargetDate(item.fecha_objetivo);
                      const isOverdue =
                        Boolean(dateInfo?.overdue) &&
                        item.estado !== "completado";

                      return (
                        <Card
                          key={item.id}
                          tone={
                            item.estado === "en_proceso"
                              ? "sky"
                              : item.estado === "completado"
                                ? "mint"
                                : "default"
                          }
                          className="p-3.5 space-y-2.5 hover-lift"
                        >
                          <div className="flex items-start justify-between gap-2">
                            <h3 className="font-heading text-h3 text-txt-main leading-snug">
                              {item.titulo}
                            </h3>
                            <div className="flex items-center gap-0.5 shrink-0">
                              <IconButton
                                size="sm"
                                aria-label={`Editar ${item.titulo}`}
                                title="Editar"
                                onClick={() => {
                                  setEditing(item);
                                  setModalOpen(true);
                                }}
                              >
                                <Pencil className="w-3.5 h-3.5" />
                              </IconButton>
                              <IconButton
                                size="sm"
                                variant="danger"
                                aria-label={`Eliminar ${item.titulo}`}
                                title="Eliminar"
                                onClick={() => setToDelete(item)}
                              >
                                <Trash2 className="w-3.5 h-3.5" />
                              </IconButton>
                            </div>
                          </div>

                          {dateInfo && (
                            <div>
                              <Badge
                                variant={isOverdue ? "danger" : "outline"}
                                size="sm"
                                icon={<Calendar />}
                              >
                                {dateInfo.text}
                              </Badge>
                            </div>
                          )}

                          {item.descripcion && (
                            <p className="text-caption text-txt-muted whitespace-pre-wrap break-words line-clamp-3">
                              {item.descripcion}
                            </p>
                          )}

                          {item.etiquetas?.length > 0 && (
                            <div className="flex flex-wrap gap-1">
                              {item.etiquetas.map((tag) => (
                                <Badge key={tag} variant="brand" size="sm">
                                  #{tag}
                                </Badge>
                              ))}
                            </div>
                          )}

                          <div className="flex items-center justify-between gap-2 pt-2 border-t border-brand-light">
                            {item.receta_id && item.receta_nombre ? (
                              <Link
                                to={`/recipes/${item.receta_id}`}
                                className="inline-flex items-center gap-1 text-caption text-brand-700 hover:underline truncate"
                              >
                                <BookOpen
                                  className="w-3.5 h-3.5 shrink-0"
                                  aria-hidden
                                />
                                <span className="truncate">
                                  {item.receta_nombre}
                                </span>
                              </Link>
                            ) : (
                              <span />
                            )}

                            <div className="inline-flex items-center gap-1 shrink-0">
                              {prevStatus && (
                                <IconButton
                                  size="sm"
                                  variant="secondary"
                                  aria-label={`Mover ${item.titulo} a ${upcomingStatusMeta[prevStatus].label}`}
                                  title={`Mover a ${upcomingStatusMeta[prevStatus].label}`}
                                  onClick={() =>
                                    handleQuickStatus(item, prevStatus)
                                  }
                                >
                                  <ChevronLeft className="w-3.5 h-3.5" />
                                </IconButton>
                              )}
                              {nextStatus && (
                                <IconButton
                                  size="sm"
                                  variant="secondary"
                                  aria-label={`Mover ${item.titulo} a ${upcomingStatusMeta[nextStatus].label}`}
                                  title={`Mover a ${upcomingStatusMeta[nextStatus].label}`}
                                  onClick={() =>
                                    handleQuickStatus(item, nextStatus)
                                  }
                                >
                                  <ChevronRight className="w-3.5 h-3.5" />
                                </IconButton>
                              )}
                            </div>
                          </div>
                        </Card>
                      );
                    })}
                  </div>
                )}
              </section>
            );
          })}
        </div>
      ) : chronological.length === 0 ? (
        <EmptyState
          icon={<CalendarDays />}
          title="No hay creaciones agendadas"
          description={
            search
              ? "Prueba cambiando los filtros de búsqueda."
              : "Agenda tu próximo postre o idea creativa para tenerlo siempre a la vista."
          }
          action={
            !search && (
              <Button
                icon={<Plus className="w-4 h-4" />}
                onClick={() => openNewInStatus("idea")}
              >
                Nueva creación
              </Button>
            )
          }
        />
      ) : (
        <div className="space-y-3">
          {chronological.map((item) => {
            const meta = upcomingStatusMeta[item.estado];
            const dateInfo = formatTargetDate(item.fecha_objetivo);
            const isOverdue =
              Boolean(dateInfo?.overdue) && item.estado !== "completado";

            return (
              <Card
                key={item.id}
                tone={
                  item.estado === "en_proceso"
                    ? "sky"
                    : item.estado === "completado"
                      ? "mint"
                      : "default"
                }
                className="flex flex-wrap items-center justify-between gap-4 py-4"
              >
                <div className="min-w-0 flex-1 space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="font-heading text-h2 text-txt-main">
                      {item.titulo}
                    </h3>
                    <Badge variant={meta.badge} size="sm">
                      {meta.label}
                    </Badge>
                    {dateInfo && (
                      <Badge
                        variant={isOverdue ? "danger" : "outline"}
                        size="sm"
                        icon={<Calendar />}
                      >
                        {dateInfo.text}
                      </Badge>
                    )}
                  </div>

                  {item.descripcion && (
                    <p className="text-small text-txt-muted">
                      {item.descripcion}
                    </p>
                  )}

                  <div className="flex flex-wrap items-center gap-2">
                    {item.receta_id && item.receta_nombre && (
                      <Link
                        to={`/recipes/${item.receta_id}`}
                        className="inline-flex items-center gap-1.5 text-caption text-brand-700 hover:underline"
                      >
                        <BookOpen className="w-3.5 h-3.5" aria-hidden />
                        {item.receta_nombre}
                      </Link>
                    )}
                    {item.etiquetas?.map((tag) => (
                      <Badge key={tag} variant="brand" size="sm">
                        #{tag}
                      </Badge>
                    ))}
                  </div>
                </div>

                <div className="flex items-center gap-2 shrink-0">
                  <Select
                    aria-label={`Estado de ${item.titulo}`}
                    value={item.estado}
                    onChange={(e) =>
                      handleQuickStatus(item, e.target.value as UpcomingStatus)
                    }
                    className="w-auto h-9 text-caption"
                  >
                    <option value="idea">Idea</option>
                    <option value="planificado">Planificado</option>
                    <option value="en_proceso">En proceso</option>
                    <option value="completado">Completado</option>
                  </Select>
                  <IconButton
                    size="sm"
                    aria-label={`Editar ${item.titulo}`}
                    title="Editar"
                    onClick={() => {
                      setEditing(item);
                      setModalOpen(true);
                    }}
                  >
                    <Pencil className="w-4 h-4" />
                  </IconButton>
                  <IconButton
                    size="sm"
                    variant="danger"
                    aria-label={`Eliminar ${item.titulo}`}
                    title="Eliminar"
                    onClick={() => setToDelete(item)}
                  >
                    <Trash2 className="w-4 h-4" />
                  </IconButton>
                </div>
              </Card>
            );
          })}
        </div>
      )}

      <UpcomingModal
        open={modalOpen}
        initial={editing}
        defaultStatus={modalDefaultStatus}
        recipes={recipes}
        onClose={() => setModalOpen(false)}
        onSave={handleSave}
      />

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar próxima creación"
        message={
          <>
            ¿Seguro que deseas eliminar <strong>{toDelete?.titulo}</strong>?
          </>
        }
        loading={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
