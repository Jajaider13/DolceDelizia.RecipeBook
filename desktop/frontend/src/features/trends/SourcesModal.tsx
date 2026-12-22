import { useEffect, useState } from "react";
import { ExternalLink, Pin, Plus, RefreshCw, Trash2 } from "lucide-react";
import { trendsApi } from "./api";
import type { TrendCategoryCount, TrendSource } from "./types";
import {
  Alert,
  Badge,
  Button,
  ConfirmDialog,
  Field,
  IconButton,
  Input,
  Modal,
  Select,
  Skeleton,
} from "../../components";

interface Props {
  open: boolean;
  categories: TrendCategoryCount[];
  onClose: () => void;
  onChanged: () => void;
  onSyncSource: (sourceId: number) => void;
}

export function SourcesModal({
  open,
  categories,
  onClose,
  onChanged,
  onSyncSource,
}: Props) {
  const [sources, setSources] = useState<TrendSource[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [url, setUrl] = useState("");
  const [nombre, setNombre] = useState("");
  const [categoria, setCategoria] = useState("");
  const [saving, setSaving] = useState(false);

  const [toDelete, setToDelete] = useState<TrendSource | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const list = await trendsApi.listSources();
      setSources(list);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error cargando tableros",
      );
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (open) {
      load();
    }
  }, [open]);

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!url.trim()) return;
    setError(null);
    setSaving(true);
    try {
      await trendsApi.createSource({
        tipo: "pinterest",
        url: url.trim(),
        nombre: nombre.trim() || undefined,
        categoria: categoria || undefined,
      });
      setUrl("");
      setNombre("");
      setCategoria("");
      await load();
      onChanged();
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "No se pudo agregar el tablero de Pinterest",
      );
    } finally {
      setSaving(false);
    }
  };

  const handleToggle = async (src: TrendSource) => {
    setError(null);
    try {
      const updated = await trendsApi.updateSource(src.id, {
        activa: !src.activa,
      });
      setSources((prev) => prev.map((s) => (s.id === src.id ? updated : s)));
      onChanged();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo actualizar la fuente",
      );
    }
  };

  const confirmDelete = async () => {
    if (!toDelete) return;
    setDeleting(true);
    setError(null);
    try {
      await trendsApi.deleteSource(toDelete.id);
      setToDelete(null);
      await load();
      onChanged();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo eliminar la fuente",
      );
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  return (
    <>
      <Modal
        open={open}
        title="Tableros y perfiles de Pinterest"
        subtitle="Administra los perfiles o tableros públicos de Pinterest que se sincronizan cada día"
        onClose={onClose}
        size="lg"
      >
        <div className="space-y-5">
          {error && <Alert kind="danger">{error}</Alert>}

          <form
            onSubmit={handleAdd}
            className="rounded-card border border-brand-light bg-surface-subtle/60 p-4 space-y-3"
          >
            <p className="text-small font-semibold text-txt-main">
              Agregar perfil o tablero de Pinterest
            </p>

            <div className="grid grid-cols-1 sm:grid-cols-12 gap-3">
              <Field
                label="Nombre (opcional)"
                htmlFor="src-name"
                className="sm:col-span-6"
              >
                <Input
                  id="src-name"
                  type="text"
                  value={nombre}
                  onChange={(e) => setNombre(e.target.value)}
                  placeholder="Ej. Mis postres navideños"
                />
              </Field>

              <Field
                label="Categoría por defecto"
                htmlFor="src-cat"
                className="sm:col-span-6"
              >
                <Select
                  id="src-cat"
                  value={categoria}
                  onChange={(e) => setCategoria(e.target.value)}
                >
                  <option value="">Detectar automáticamente</option>
                  {categories.map((c) => (
                    <option key={c.slug} value={c.slug}>
                      {c.label}
                    </option>
                  ))}
                </Select>
              </Field>
            </div>

            <div className="flex flex-wrap sm:flex-nowrap items-end gap-2.5">
              <Field
                label="Enlace oficial de Pinterest"
                htmlFor="src-url"
                className="flex-1 min-w-52"
              >
                <Input
                  id="src-url"
                  type="text"
                  required
                  value={url}
                  onChange={(e) => setUrl(e.target.value)}
                  placeholder="https://www.pinterest.com/usuario/ o .../usuario/tablero/"
                />
              </Field>
              <Button
                type="submit"
                loading={saving}
                icon={<Plus className="w-4 h-4" />}
              >
                Agregar
              </Button>
            </div>
          </form>

          <div className="space-y-2 max-h-80 overflow-y-auto pr-1">
            {loading ? (
              [0, 1, 2].map((i) => <Skeleton key={i} className="h-14 w-full" />)
            ) : (
              sources.map((src) => (
                <div
                  key={src.id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-control border border-brand-light bg-surface px-3.5 py-2.5"
                >
                  <div className="min-w-0 flex-1 space-y-0.5">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium text-small text-txt-main truncate">
                        {src.nombre}
                      </span>
                      <Badge variant="berry" size="sm" icon={<Pin />}>
                        Pinterest
                      </Badge>
                      <Badge variant="subtle" size="sm" className="font-mono">
                        {src.total_items} pines
                      </Badge>
                      {!src.activa && (
                        <Badge variant="warning" size="sm">
                          Pausada
                        </Badge>
                      )}
                    </div>
                    <p className="text-caption text-txt-muted truncate">
                      {src.url}
                    </p>
                    {src.ultimo_error && (
                      <p className="text-caption text-danger truncate">
                        Último aviso: {src.ultimo_error}
                      </p>
                    )}
                  </div>

                  <div className="flex items-center gap-1 shrink-0">
                    <a
                      href={src.url}
                      target="_blank"
                      rel="noopener noreferrer"
                      aria-label={`Abrir ${src.nombre} en Pinterest`}
                      title="Abrir en Pinterest"
                      className="inline-flex items-center justify-center w-8 h-8 rounded-control text-txt-muted hover:bg-brand-100 hover:text-brand-700 transition-colors"
                    >
                      <ExternalLink className="w-4 h-4" />
                    </a>
                    <IconButton
                      size="sm"
                      aria-label={`Sincronizar ${src.nombre}`}
                      title="Sincronizar este tablero"
                      onClick={() => onSyncSource(src.id)}
                    >
                      <RefreshCw className="w-4 h-4" />
                    </IconButton>
                    <Button
                      size="sm"
                      variant={src.activa ? "secondary" : "mint"}
                      onClick={() => handleToggle(src)}
                    >
                      {src.activa ? "Pausar" : "Activar"}
                    </Button>
                    <IconButton
                      size="sm"
                      variant="danger"
                      aria-label={`Eliminar ${src.nombre}`}
                      title="Eliminar tablero"
                      onClick={() => setToDelete(src)}
                    >
                      <Trash2 className="w-4 h-4" />
                    </IconButton>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </Modal>

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar tablero de Pinterest"
        message={
          <>
            ¿Seguro que deseas eliminar <strong>{toDelete?.nombre}</strong> y
            sus pines guardados?
          </>
        }
        loading={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </>
  );
}
