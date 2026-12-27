import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  BookOpen,
  Cake,
  Calendar,
  CalendarDays,
  Camera,
  Check,
  CheckCircle2,
  ClipboardList,
  Copy,
  Flame,
  NotebookPen,
  Package,
  Pin,
  Plus,
  Sparkles,
} from "lucide-react";
import { executionsApi } from "../executions/api";
import type { Execution } from "../executions/types";
import { recipesApi } from "../recipes/api";
import type { Recipe } from "../recipes/types";
import { pantryApi } from "../pantry/api";
import type { PantryItem } from "../pantry/types";
import { notesApi } from "../notes/api";
import type { Note } from "../notes/types";
import { upcomingApi } from "../upcoming/api";
import type { UpcomingCreation } from "../upcoming/types";
import { upcomingStatusMeta } from "../upcoming/UpcomingPage";
import { photosApi } from "../photos/api";
import type { Photo } from "../photos/types";
import { ordersApi } from "../orders/api";
import type { Order } from "../orders/types";
import { orderStatusMeta } from "../orders/orderUtils";
import { clientsApi } from "../clients/api";
import type { UpcomingReminder } from "../clients/types";
import {
  buildReminderWhatsAppText,
  formatDaysUntilLabel,
  formatSpecialDate,
} from "../clients/clientUtils";
import { formatCOP } from "../../lib/currency";
import {
  Alert,
  Badge,
  BotanicalDecor,
  Button,
  ButtonLink,
  Card,
  CardHeader,
  EmptyState,
  Heart,
  HeroBanner,
  RecipeCard,
  Skeleton,
  StatCard,
} from "../../components";

export function DashboardPage() {
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [active, setActive] = useState<Execution[]>([]);
  const [recent, setRecent] = useState<Execution[]>([]);
  const [pantry, setPantry] = useState<PantryItem[]>([]);
  const [notes, setNotes] = useState<Note[]>([]);
  const [upcoming, setUpcoming] = useState<UpcomingCreation[]>([]);
  const [photos, setPhotos] = useState<Photo[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [reminders, setReminders] = useState<UpcomingReminder[]>([]);
  const [copiedRemId, setCopiedRemId] = useState<number | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const load = async () => {
      setLoading(true);
      setError(null);
      try {
        const [
          recs,
          inProg,
          latest,
          pantryList,
          noteList,
          upList,
          photoList,
          ordList,
          remList,
        ] = await Promise.all([
          recipesApi.list(),
          executionsApi.list({ estado: "in_progress", limit: 10 }),
          executionsApi.list({ estado: "completed", limit: 5 }),
          pantryApi.list(),
          notesApi.list(),
          upcomingApi.list(),
          photosApi.list(),
          ordersApi.list(),
          clientsApi.getReminders(30),
        ]);
        setRecipes(recs);
        setActive(inProg);
        setRecent(latest);
        setPantry(pantryList);
        setNotes(noteList);
        setUpcoming(upList);
        setPhotos(photoList);
        setOrders(ordList);
        setReminders(remList);
      } catch (err) {
        setError(
          err instanceof Error
            ? err.message
            : "No se pudo conectar con la API local",
        );
      } finally {
        setLoading(false);
      }
    };
    load();
  }, []);

  const handleToggleFavorite = async (rec: Recipe) => {
    const nextFav = !rec.es_favorita;
    setRecipes((prev) =>
      prev.map((item) =>
        item.id === rec.id ? { ...item, es_favorita: nextFav } : item,
      ),
    );
    try {
      await recipesApi.setFavorite(rec.id, nextFav);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo actualizar favorito",
      );
      setRecipes((prev) =>
        prev.map((item) =>
          item.id === rec.id ? { ...item, es_favorita: rec.es_favorita } : item,
        ),
      );
    }
  };

  const recentRecipes = useMemo(
    () =>
      [...recipes]
        .sort((a, b) => (b.created_at ?? "").localeCompare(a.created_at ?? ""))
        .slice(0, 3),
    [recipes],
  );

  const pantryInStockCount = useMemo(
    () => pantry.filter((item) => item.en_stock).length,
    [pantry],
  );

  const pantryPreview = useMemo(() => {
    const prioritized = [...pantry].sort((a, b) => {
      const rank = (it: PantryItem) => (!it.en_stock ? 0 : it.stock_bajo ? 1 : 2);
      return rank(a) - rank(b) || a.nombre.localeCompare(b.nombre);
    });
    return prioritized.slice(0, 5);
  }, [pantry]);

  const totalPhotosCount = useMemo(() => {
    const recipeCovers = recipes.filter((r) => Boolean(r.imagen_url)).length;
    return photos.length + recipeCovers;
  }, [photos, recipes]);

  const pendingUpcoming = useMemo(
    () => upcoming.filter((item) => item.estado !== "completado"),
    [upcoming],
  );

  const topNotes = useMemo(() => notes.slice(0, 3), [notes]);

  const upcomingOrders = useMemo(
    () =>
      orders
        .filter((o) => o.estado !== "entregado" && o.estado !== "cancelado")
        .slice(0, 5),
    [orders],
  );

  const handleCopyReminder = async (rem: UpcomingReminder) => {
    try {
      await navigator.clipboard.writeText(buildReminderWhatsAppText(rem));
      setCopiedRemId(rem.fecha_id);
      window.setTimeout(() => setCopiedRemId(null), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  return (
    <div className="space-y-6">
      <HeroBanner />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-5">
        <StatCard
          to="/recipes"
          tone="brand"
          icon={<BookOpen />}
          value={loading ? "—" : recipes.length}
          label="Recetas guardadas"
        />
        <StatCard
          to="/pantry"
          tone="mint"
          icon={<Package />}
          value={loading ? "—" : pantryInStockCount}
          label="En despensa"
        />
        <StatCard
          to="/photos"
          tone="cream"
          icon={<Camera />}
          value={loading ? "—" : totalPhotosCount}
          label="Mis fotos"
        />
        <StatCard
          to="/upcoming"
          tone="sky"
          icon={<CalendarDays />}
          value={loading ? "—" : pendingUpcoming.length}
          label="Próximas creaciones"
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <div className="lg:col-span-8 space-y-6">
          {upcomingOrders.length > 0 && (
            <Card>
              <CardHeader
                title="Próximas Entregas"
                icon={<ClipboardList />}
                iconTone="berry"
                actionTo="/orders"
                actionLabel="Ver pedidos"
              />
              <div className="divide-y divide-brand-light/70">
                {upcomingOrders.map((o) => {
                  const meta = orderStatusMeta[o.estado];
                  const handleCopyReminder = async (rem: UpcomingReminder) => {
    try {
      await navigator.clipboard.writeText(buildReminderWhatsAppText(rem));
      setCopiedRemId(rem.fecha_id);
      window.setTimeout(() => setCopiedRemId(null), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  return (
                    <Link
                      key={o.id}
                      to="/orders"
                      className="py-2.5 flex flex-wrap items-center justify-between gap-2 hover:bg-surface-subtle/50 rounded-control px-2 -mx-2 transition-colors"
                    >
                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <span className="font-mono text-caption text-brand-700 font-semibold">
                            {o.codigo}
                          </span>
                          <span className="font-medium text-txt-main truncate">
                            {o.cliente_nombre}
                          </span>
                          <Badge size="sm" variant={meta.variant}>
                            {meta.label}
                          </Badge>
                        </div>
                        <p className="text-caption text-txt-muted truncate">
                          {o.fecha_entrega || "Sin fecha"}
                          {o.hora_entrega ? ` · ${o.hora_entrega}` : ""} ·{" "}
                          {o.items.map((it) => it.nombre).join(", ")}
                        </p>
                      </div>
                      <span className="font-mono text-small font-semibold text-txt-main tabular-nums shrink-0">
                        {o.saldo_pendiente_cop > 0
                          ? `Saldo ${formatCOP(o.saldo_pendiente_cop)}`
                          : "Pagado"}
                      </span>
                    </Link>
                  );
                })}
              </div>
            </Card>
          )}

          {reminders.length > 0 && (
            <Card>
              <CardHeader
                title="Cumpleaños y fechas especiales (30 días)"
                icon={<Cake />}
                iconTone="berry"
                actionTo="/clients"
                actionLabel="Ver clientes"
              />
              <div className="divide-y divide-border">
                {reminders.slice(0, 4).map((rem) => (
                  <div
                    key={rem.fecha_id}
                    className="py-2.5 flex flex-wrap items-center justify-between gap-3"
                  >
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="font-medium text-small text-txt-main">
                          {rem.cliente_nombre}
                        </span>
                        <Badge
                          size="sm"
                          variant={rem.dias_restantes <= 3 ? "warning" : "brand"}
                        >
                          {formatDaysUntilLabel(rem.dias_restantes)}
                        </Badge>
                      </div>
                      <p className="text-caption text-txt-muted">
                        {rem.etiqueta} · {formatSpecialDate(rem.mes, rem.dia)}
                      </p>
                    </div>
                    <Button
                      size="sm"
                      variant={copiedRemId === rem.fecha_id ? "mint" : "secondary"}
                      icon={
                        copiedRemId === rem.fecha_id ? (
                          <Check className="w-3.5 h-3.5" />
                        ) : (
                          <Copy className="w-3.5 h-3.5" />
                        )
                      }
                      onClick={() => handleCopyReminder(rem)}
                    >
                      {copiedRemId === rem.fecha_id ? "¡Copiado!" : "WhatsApp"}
                    </Button>
                  </div>
                ))}
              </div>
            </Card>
          )}

          <Card>
            <CardHeader
              title="Mis Recetas Recientes"
              icon={<BookOpen />}
              iconTone="default"
              actionTo="/recipes"
              actionLabel="Ver todas"
            />
            {loading ? (
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                {[0, 1, 2].map((i) => (
                  <Skeleton key={i} className="h-48 w-full rounded-card" />
                ))}
              </div>
            ) : recentRecipes.length === 0 ? (
              <EmptyState
                icon={<Sparkles />}
                title="Aún no tienes recetas"
                description="Crea tu primera receta para empezar a escalar tandas y registrar tu producción."
                action={
                  <ButtonLink
                    to="/recipes/new"
                    icon={<Plus className="w-4 h-4" />}
                  >
                    Crear receta
                  </ButtonLink>
                }
              />
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                {recentRecipes.map((rec) => (
                  <RecipeCard
                    key={rec.id}
                    recipe={rec}
                    onToggleFavorite={handleToggleFavorite}
                  />
                ))}
              </div>
            )}
          </Card>

          <Card tone="tint">
            <CardHeader
              title="Próximas Creaciones"
              icon={<CalendarDays />}
              iconTone="tint"
              actionTo="/upcoming"
              actionLabel="Ver agenda"
            />
            {loading ? (
              <div className="space-y-2">
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-12 w-full" />
              </div>
            ) : pendingUpcoming.length === 0 ? (
              <p className="text-small text-txt-muted py-2">
                No tienes creaciones pendientes. Agenda tus próximas ideas dulces.
              </p>
            ) : (
              <ul className="divide-y divide-brand-200/70">
                {pendingUpcoming.slice(0, 4).map((item) => {
                  const meta = upcomingStatusMeta[item.estado];
                  const handleCopyReminder = async (rem: UpcomingReminder) => {
    try {
      await navigator.clipboard.writeText(buildReminderWhatsAppText(rem));
      setCopiedRemId(rem.fecha_id);
      window.setTimeout(() => setCopiedRemId(null), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  return (
                    <li
                      key={item.id}
                      className="py-2.5 flex items-center justify-between gap-3"
                    >
                      <div className="min-w-0">
                        <p className="font-medium text-small text-txt-main truncate">
                          {item.titulo}
                        </p>
                        <div className="flex flex-wrap items-center gap-2 mt-0.5 text-caption text-txt-muted">
                          {item.fecha_objetivo && (
                            <span className="inline-flex items-center gap-1">
                              <Calendar className="w-3 h-3" aria-hidden />
                              {item.fecha_objetivo}
                            </span>
                          )}
                          {item.receta_nombre && (
                            <span className="truncate">
                              · {item.receta_nombre}
                            </span>
                          )}
                        </div>
                      </div>
                      <Badge variant={meta.badge} size="sm" className="shrink-0">
                        {meta.label}
                      </Badge>
                    </li>
                  );
                })}
              </ul>
            )}
          </Card>

          <Card tone="sky">
            <CardHeader
              title="En producción ahora"
              icon={<Flame />}
              iconTone="sky"
              actionTo="/executions"
              actionLabel="Ver historial"
            />
            {loading ? (
              <Skeleton className="h-16 w-full" />
            ) : active.length === 0 ? (
              <p className="text-small text-txt-muted py-2">
                No hay tandas activas en este momento.
              </p>
            ) : (
              <ul className="divide-y divide-sky-200/70">
                {active.map((ex) => (
                  <li
                    key={ex.id}
                    className="py-2.5 flex items-center justify-between gap-3"
                  >
                    <div className="min-w-0">
                      <p className="font-medium text-small text-txt-main truncate">
                        {ex.snapshot.nombre}
                      </p>
                      <p className="text-caption text-txt-muted">
                        Esperado: {ex.rendimiento_esperado}{" "}
                        {ex.unidad_rendimiento}{" "}
                        <span className="font-mono">(x{ex.factor})</span>
                      </p>
                    </div>
                    <div className="flex items-center gap-2 shrink-0">
                      <Badge variant="warning">En progreso</Badge>
                      <ButtonLink
                        to="/executions"
                        variant="secondary"
                        size="sm"
                      >
                        Cerrar →
                      </ButtonLink>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>

        <div className="lg:col-span-4 space-y-6">
          <Card tone="mint">
            <CardHeader
              title="Mi Despensa"
              icon={<Package />}
              iconTone="mint"
              actionTo="/pantry"
              actionLabel="Gestionar"
            />
            {loading ? (
              <div className="space-y-2">
                <Skeleton className="h-9 w-full" />
                <Skeleton className="h-9 w-full" />
              </div>
            ) : pantryPreview.length === 0 ? (
              <p className="text-small text-txt-muted py-2">
                Aún no registras insumos en tu despensa.
              </p>
            ) : (
              <ul className="divide-y divide-mint-200/80">
                {pantryPreview.map((item) => {
                  const variant = !item.en_stock
                    ? "danger"
                    : item.stock_bajo
                      ? "warning"
                      : "success";
                  const handleCopyReminder = async (rem: UpcomingReminder) => {
    try {
      await navigator.clipboard.writeText(buildReminderWhatsAppText(rem));
      setCopiedRemId(rem.fecha_id);
      window.setTimeout(() => setCopiedRemId(null), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  return (
                    <li
                      key={item.id}
                      className="py-2 flex items-center justify-between gap-2"
                    >
                      <span className="text-small font-medium text-txt-main truncate">
                        {item.nombre}
                      </span>
                      <Badge
                        variant={variant}
                        size="sm"
                        className="font-mono shrink-0"
                      >
                        {item.cantidad} {item.unidad}
                      </Badge>
                    </li>
                  );
                })}
              </ul>
            )}
          </Card>

          <Card tone="cream">
            <CardHeader
              title="Notas Rápidas"
              icon={<NotebookPen />}
              iconTone="cream"
              actionTo="/notes"
              actionLabel="Ver todas"
            />
            {loading ? (
              <div className="space-y-2">
                <Skeleton className="h-10 w-full" />
                <Skeleton className="h-10 w-full" />
              </div>
            ) : topNotes.length === 0 ? (
              <p className="text-small text-txt-muted py-2">
                Guarda tus trucos y apuntes de repostería aquí.
              </p>
            ) : (
              <ul className="divide-y divide-accent-200/80">
                {topNotes.map((note) => (
                  <li key={note.id} className="py-2.5 space-y-1">
                    <div className="flex items-center justify-between gap-2">
                      <p className="font-medium text-small text-txt-main truncate flex items-center gap-1.5">
                        {note.fijada && (
                          <Pin
                            className="w-3.5 h-3.5 text-accent-700 fill-current shrink-0"
                            aria-hidden
                          />
                        )}
                        <span className="truncate">{note.titulo}</span>
                      </p>
                      {note.etiqueta && (
                        <Badge variant="accent" size="sm" className="shrink-0">
                          {note.etiqueta}
                        </Badge>
                      )}
                    </div>
                    {note.contenido && (
                      <p className="text-caption text-txt-muted line-clamp-2">
                        {note.contenido}
                      </p>
                    )}
                  </li>
                ))}
              </ul>
            )}
          </Card>

          <Card>
            <CardHeader
              title="Últimas completadas"
              icon={<CheckCircle2 />}
              iconTone="mint"
              actionTo="/executions"
              actionLabel="Ver todas"
            />
            {loading ? (
              <div className="space-y-2">
                <Skeleton className="h-10 w-full" />
                <Skeleton className="h-10 w-full" />
              </div>
            ) : recent.length === 0 ? (
              <p className="text-small text-txt-muted py-2">
                Aún no hay tandas completadas.
              </p>
            ) : (
              <ul className="divide-y divide-brand-light">
                {recent.map((ex) => {
                  const ok = Math.abs(ex.varianza_pct ?? 0) <= 5;
                  const handleCopyReminder = async (rem: UpcomingReminder) => {
    try {
      await navigator.clipboard.writeText(buildReminderWhatsAppText(rem));
      setCopiedRemId(rem.fecha_id);
      window.setTimeout(() => setCopiedRemId(null), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  return (
                    <li
                      key={ex.id}
                      className="py-2.5 flex items-center justify-between gap-2"
                    >
                      <div className="min-w-0">
                        <p className="font-medium text-small text-txt-main truncate">
                          {ex.snapshot.nombre}
                        </p>
                        <p className="text-caption text-txt-muted font-mono">
                          {ex.rendimiento_real} / {ex.rendimiento_esperado}{" "}
                          {ex.unidad_rendimiento}
                        </p>
                      </div>
                      {ex.varianza_pct !== undefined ? (
                        <Badge
                          variant={ok ? "success" : "danger"}
                          className="font-mono shrink-0"
                        >
                          {ex.varianza_pct > 0
                            ? `+${ex.varianza_pct}%`
                            : `${ex.varianza_pct}%`}
                        </Badge>
                      ) : (
                        <span className="text-caption text-txt-muted">—</span>
                      )}
                    </li>
                  );
                })}
              </ul>
            )}
          </Card>

          <Link
            to="/recipes/new"
            className="group hover-lift relative overflow-hidden flex items-center gap-4 rounded-panel bg-brand-gradient p-5 text-white shadow-brand"
          >
            <BotanicalDecor
              variant="hydrangea"
              className="absolute -right-5 -bottom-5 w-24 h-24 object-contain opacity-45"
            />
            <span className="relative z-10 flex items-center justify-center w-11 h-11 rounded-control bg-[#fef3c7] text-[#452668] shadow-card dark:bg-linear-to-br dark:from-[#fef08a] dark:via-[#fde047] dark:to-[#f59e0b] dark:text-[#24113b] dark:shadow-[0_0_24px_rgba(253,224,71,0.65)] shrink-0 transition-transform duration-200 group-hover:scale-105">
              <Plus className="w-6 h-6 stroke-[2.5]" />
            </span>
            <div className="relative z-10 min-w-0">
              <p className="font-brand text-2xl leading-none">
                Agregar Nueva Receta
              </p>
              <p className="text-caption text-white/90 mt-1">
                Guarda tu próxima creación dulce{" "}
                <Heart className="text-[#fef08a] align-middle" />
              </p>
            </div>
          </Link>
        </div>
      </div>
    </div>
  );
}
