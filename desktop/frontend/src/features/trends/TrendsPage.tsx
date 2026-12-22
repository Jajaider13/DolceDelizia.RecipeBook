import { useCallback, useEffect, useState } from "react";
import {
  Bookmark,
  CalendarPlus,
  ExternalLink,
  Pin,
  RefreshCw,
  Settings2,
  Sparkles,
} from "lucide-react";
import { mediaUrl } from "../../api/client";
import { trendsApi } from "./api";
import { SourcesModal } from "./SourcesModal";
import { TrendDetailModal } from "./TrendDetailModal";
import type { TrendItem, TrendStatus } from "./types";
import { cn } from "../../lib/cn";
import {
  Alert,
  Badge,
  Button,
  Card,
  EmptyState,
  IconButton,
  PageHeader,
  SearchBar,
  Skeleton,
} from "../../components";

function formatSyncTime(iso?: string): string {
  if (!iso) return "Aún sin sincronizar";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "Aún sin sincronizar";
  return d.toLocaleString("es-ES", {
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function TrendsPage() {
  const [status, setStatus] = useState<TrendStatus | null>(null);
  const [items, setItems] = useState<TrendItem[]>([]);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const [search, setSearch] = useState("");
  const [categoria, setCategoria] = useState("");
  const [onlySaved, setOnlySaved] = useState(false);

  const [sourcesOpen, setSourcesOpen] = useState(false);
  const [selected, setSelected] = useState<TrendItem | null>(null);

  const loadStatus = useCallback(async () => {
    try {
      const st = await trendsApi.status();
      setStatus(st);
      return st;
    } catch {
      return null;
    }
  }, []);

  const loadItems = useCallback(
    async (offset = 0, append = false) => {
      if (append) setLoadingMore(true);
      else setLoading(true);
      setError(null);
      try {
        const res = await trendsApi.listItems({
          q: search.trim() || undefined,
          categoria: categoria || undefined,
          tipo: "pinterest",
          guardado: onlySaved ? true : undefined,
          limit: 36,
          offset,
        });
        setItems((prev) => (append ? [...prev, ...res.data] : res.data));
        setHasMore(res.hasMore);
      } catch (err) {
        setError(
          err instanceof Error
            ? err.message
            : "Error cargando tendencias de Pinterest",
        );
      } finally {
        setLoading(false);
        setLoadingMore(false);
      }
    },
    [search, categoria, onlySaved],
  );

  useEffect(() => {
    loadStatus();
  }, [loadStatus]);

  useEffect(() => {
    const t = window.setTimeout(() => {
      loadItems(0, false);
    }, 150);
    return () => window.clearTimeout(t);
  }, [loadItems]);

  useEffect(() => {
    if (!status?.running) return;
    const id = window.setInterval(async () => {
      const next = await loadStatus();
      if (next && !next.running) {
        await loadItems(0, false);
        if (next.last_result) {
          setNotice(
            `Pinterest sincronizado: ${next.last_result.nuevos} pines nuevos y ${next.last_result.imagenes_guardadas} imágenes guardadas en local.`,
          );
        }
      }
    }, 2000);
    return () => window.clearInterval(id);
  }, [status?.running, loadStatus, loadItems]);

  const handleSync = async (sourceId?: number) => {
    setError(null);
    setNotice(null);
    try {
      const st = await trendsApi.sync(sourceId);
      setStatus(st);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "No se pudo iniciar la sincronización",
      );
    }
  };

  const handleToggleSave = async (item: TrendItem) => {
    const next = !item.guardado;
    setItems((prev) =>
      prev.map((it) => (it.id === item.id ? { ...it, guardado: next } : it)),
    );
    if (selected?.id === item.id) {
      setSelected({ ...selected, guardado: next });
    }
    try {
      await trendsApi.updateItem(item.id, { guardado: next });
      loadStatus();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo actualizar el estado",
      );
      await loadItems(0, false);
    }
  };

  const handleDiscard = async (item: TrendItem) => {
    setItems((prev) => prev.filter((it) => it.id !== item.id));
    try {
      await trendsApi.updateItem(item.id, { descartado: true });
      loadStatus();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo descartar la idea",
      );
      await loadItems(0, false);
    }
  };

  const handleSendToUpcoming = async (item: TrendItem) => {
    await trendsApi.toUpcoming(item.id);
    setItems((prev) =>
      prev.map((it) => (it.id === item.id ? { ...it, guardado: true } : it)),
    );
    if (selected?.id === item.id) {
      setSelected({ ...selected, guardado: true });
    }
    setNotice(`"${item.titulo}" se agregó a Próximas Creaciones.`);
    loadStatus();
  };

  const activeCategories = (status?.categorias ?? []).filter(
    (c) => c.total > 0 || c.slug === categoria,
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Tendencias"
        subtitle={
          status
            ? `Pinterest · Sincronización diaria automática (${status.fuentes_activas} tableros activos) · Última: ${formatSyncTime(status.last_sync_at)}`
            : "Ideas diarias de repostería desde Pinterest guardadas en local"
        }
        actions={
          <>
            <Button
              variant="secondary"
              icon={<Settings2 className="w-4 h-4" />}
              onClick={() => setSourcesOpen(true)}
            >
              Tableros ({status?.fuentes_activas ?? 0})
            </Button>
            <Button
              variant="primary"
              loading={Boolean(status?.running)}
              icon={<RefreshCw className="w-4 h-4" />}
              onClick={() => handleSync()}
            >
              {status?.running ? "Actualizando..." : "Actualizar ahora"}
            </Button>
          </>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}
      {notice && <Alert kind="success">{notice}</Alert>}

      <div className="flex flex-wrap items-center gap-3">
        <SearchBar
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Buscar pines por postre o tablero..."
          aria-label="Buscar tendencias de Pinterest"
          className="w-full sm:w-72"
        />

        <Button
          variant={onlySaved ? "accent" : "secondary"}
          icon={
            <Bookmark
              className={`w-4 h-4 ${onlySaved ? "fill-current" : ""}`}
            />
          }
          onClick={() => setOnlySaved((v) => !v)}
          aria-pressed={onlySaved}
        >
          Guardadas
        </Button>
      </div>

      {activeCategories.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            onClick={() => setCategoria("")}
            className={cn(
              "rounded-pill px-3 py-1 text-caption font-medium transition-colors cursor-pointer border",
              categoria === ""
                ? "bg-brand-gradient text-white border-transparent shadow-card"
                : "bg-surface text-txt-muted border-brand-light hover:text-txt-main",
            )}
          >
            Todas ({status?.total_items ?? 0})
          </button>
          {activeCategories.map((cat) => (
            <button
              key={cat.slug}
              type="button"
              onClick={() =>
                setCategoria((cur) => (cur === cat.slug ? "" : cat.slug))
              }
              className={cn(
                "rounded-pill px-3 py-1 text-caption font-medium transition-colors cursor-pointer border",
                categoria === cat.slug
                  ? "bg-brand-gradient text-white border-transparent shadow-card"
                  : "bg-surface text-txt-muted border-brand-light hover:text-txt-main",
              )}
            >
              {cat.label} ({cat.total})
            </button>
          ))}
        </div>
      )}

      {loading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
          {[0, 1, 2, 3, 4, 5, 6, 7].map((i) => (
            <Skeleton key={i} className="h-64 w-full rounded-card" />
          ))}
        </div>
      ) : items.length === 0 ? (
        <EmptyState
          icon={<Pin />}
          title={
            status && status.total_items === 0
              ? "Todavía no hay pines guardados"
              : "No hay pines con esos filtros"
          }
          description={
            status && status.total_items === 0
              ? "Pulsa «Actualizar ahora» para traer ideas frescas desde tus tableros de Pinterest, o deja que el cron diario las sincronice automáticamente."
              : "Prueba cambiando la categoría o el texto de búsqueda."
          }
          action={
            status && status.total_items === 0 ? (
              <Button
                icon={<RefreshCw className="w-4 h-4" />}
                loading={Boolean(status?.running)}
                onClick={() => handleSync()}
              >
                Sincronizar Pinterest
              </Button>
            ) : undefined
          }
        />
      ) : (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
            {items.map((item) => {
              const imgSrc = item.imagen_url ? mediaUrl(item.imagen_url) : "";
              return (
                <Card
                  key={item.id}
                  padded={false}
                  className="hover-lift group overflow-hidden flex flex-col justify-between"
                >
                  <div>
                    <button
                      type="button"
                      onClick={() => setSelected(item)}
                      className="relative block w-full aspect-4/3 overflow-hidden bg-surface-subtle cursor-pointer"
                    >
                      {imgSrc ? (
                        <img
                          src={imgSrc}
                          alt={item.titulo}
                          loading="lazy"
                          className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
                        />
                      ) : (
                        <span className="absolute inset-0 flex items-center justify-center text-brand-500/60">
                          <Sparkles className="w-10 h-10" aria-hidden />
                        </span>
                      )}

                      <Badge
                        size="sm"
                        variant="brand"
                        className="absolute top-2 right-2 backdrop-blur-xs shadow-card"
                      >
                        {item.categoria_label}
                      </Badge>
                    </button>

                    <div className="p-3.5 space-y-1">
                      <button
                        type="button"
                        onClick={() => setSelected(item)}
                        className="text-left font-heading text-h3 text-txt-main line-clamp-2 hover:text-brand-700 transition-colors cursor-pointer"
                      >
                        {item.titulo}
                      </button>
                      <p className="text-caption text-txt-muted truncate">
                        {item.fuente_nombre}
                      </p>
                    </div>
                  </div>

                  <div className="px-3.5 pb-3 pt-2 border-t border-brand-light flex items-center justify-between gap-2">
                    <div className="flex items-center gap-1">
                      <IconButton
                        size="sm"
                        aria-label={
                          item.guardado
                            ? `Quitar ${item.titulo} de guardadas`
                            : `Guardar ${item.titulo}`
                        }
                        title={item.guardado ? "Guardada" : "Guardar idea"}
                        onClick={() => handleToggleSave(item)}
                        className={item.guardado ? "text-accent-700" : undefined}
                      >
                        <Bookmark
                          className={`w-4 h-4 ${item.guardado ? "fill-current" : ""}`}
                        />
                      </IconButton>

                      <a
                        href={item.url_origen}
                        target="_blank"
                        rel="noopener noreferrer"
                        aria-label={`Abrir ${item.titulo} en Pinterest`}
                        title="Abrir en Pinterest"
                        className="inline-flex items-center justify-center w-8 h-8 rounded-control text-txt-muted hover:bg-brand-100 hover:text-brand-700 transition-colors"
                      >
                        <ExternalLink className="w-4 h-4" />
                      </a>
                    </div>

                    <Button
                      size="sm"
                      variant="secondary"
                      icon={<CalendarPlus className="w-3.5 h-3.5" />}
                      onClick={() => handleSendToUpcoming(item)}
                    >
                      Agendar
                    </Button>
                  </div>
                </Card>
              );
            })}
          </div>

          {hasMore && (
            <div className="flex justify-center pt-2">
              <Button
                variant="secondary"
                loading={loadingMore}
                onClick={() => loadItems(items.length, true)}
              >
                Cargar más pines
              </Button>
            </div>
          )}
        </>
      )}

      <SourcesModal
        open={sourcesOpen}
        categories={status?.categorias ?? []}
        onClose={() => setSourcesOpen(false)}
        onChanged={() => {
          loadStatus();
          loadItems(0, false);
        }}
        onSyncSource={(id) => {
          setSourcesOpen(false);
          handleSync(id);
        }}
      />

      <TrendDetailModal
        item={selected}
        onClose={() => setSelected(null)}
        onToggleSave={handleToggleSave}
        onDiscard={handleDiscard}
        onSendToUpcoming={handleSendToUpcoming}
      />
    </div>
  );
}
