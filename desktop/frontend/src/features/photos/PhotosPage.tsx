import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { BookOpen, Camera, Pencil, Plus, Trash2 } from "lucide-react";
import { mediaUrl } from "../../api/client";
import { recipesApi } from "../recipes/api";
import type { Recipe } from "../recipes/types";
import { photosApi } from "./api";
import { PhotoUploadModal } from "./PhotoUploadModal";
import type { Photo, UpdatePhotoInput } from "./types";
import {
  Alert,
  Badge,
  Button,
  ButtonLink,
  ConfirmDialog,
  EmptyState,
  Field,
  Input,
  Modal,
  PageHeader,
  SearchBar,
  SegmentedControl,
  Select,
  Skeleton,
  Textarea,
} from "../../components";

type SourceFilter = "all" | "gallery" | "covers";

interface GalleryItem {
  key: string;
  source: "gallery" | "cover";
  titulo: string;
  descripcion?: string;
  imagen_url: string;
  receta_id?: number;
  receta_nombre?: string;
  created_at?: string;
  photo?: Photo;
}

export function PhotosPage() {
  const [photos, setPhotos] = useState<Photo[]>([]);
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [search, setSearch] = useState("");
  const [sourceFilter, setSourceFilter] = useState<SourceFilter>("all");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [uploadOpen, setUploadOpen] = useState(false);
  const [selected, setSelected] = useState<GalleryItem | null>(null);
  const [editingMeta, setEditingMeta] = useState(false);
  const [editTitle, setEditTitle] = useState("");
  const [editDesc, setEditDesc] = useState("");
  const [editRecipeId, setEditRecipeId] = useState("");
  const [savingMeta, setSavingMeta] = useState(false);

  const [toDelete, setToDelete] = useState<Photo | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const [photoList, recList] = await Promise.all([
        photosApi.list(),
        recipesApi.list(),
      ]);
      setPhotos(photoList);
      setRecipes(recList);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error cargando fotos");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const combined = useMemo<GalleryItem[]>(() => {
    const galleryItems: GalleryItem[] = photos.map((p) => ({
      key: `gallery-${p.id}`,
      source: "gallery",
      titulo: p.titulo || p.receta_nombre || "Foto sin título",
      descripcion: p.descripcion,
      imagen_url: p.imagen_url,
      receta_id: p.receta_id,
      receta_nombre: p.receta_nombre,
      created_at: p.created_at,
      photo: p,
    }));

    const coverItems: GalleryItem[] = recipes
      .filter((r) => Boolean(r.imagen_url))
      .map((r) => ({
        key: `cover-${r.id}`,
        source: "cover",
        titulo: r.nombre,
        descripcion: r.descripcion,
        imagen_url: r.imagen_url!,
        receta_id: r.id,
        receta_nombre: r.nombre,
        created_at: r.created_at,
      }));

    return [...galleryItems, ...coverItems].sort((a, b) =>
      (b.created_at ?? "").localeCompare(a.created_at ?? ""),
    );
  }, [photos, recipes]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return combined.filter((item) => {
      if (sourceFilter === "gallery" && item.source !== "gallery") return false;
      if (sourceFilter === "covers" && item.source !== "cover") return false;
      if (
        q &&
        !item.titulo.toLowerCase().includes(q) &&
        !(item.descripcion ?? "").toLowerCase().includes(q) &&
        !(item.receta_nombre ?? "").toLowerCase().includes(q)
      ) {
        return false;
      }
      return true;
    });
  }, [combined, sourceFilter, search]);

  const handleUpload = async (
    file: File,
    meta: { titulo?: string; descripcion?: string; receta_id?: number },
  ) => {
    await photosApi.upload(file, meta);
    await load();
  };

  const openLightbox = (item: GalleryItem) => {
    setSelected(item);
    setEditingMeta(false);
    setEditTitle(item.photo?.titulo ?? item.titulo);
    setEditDesc(item.photo?.descripcion ?? "");
    setEditRecipeId(item.receta_id ? String(item.receta_id) : "");
  };

  const handleSaveMeta = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selected?.photo) return;
    setSavingMeta(true);
    setError(null);
    try {
      const payload: UpdatePhotoInput = {
        titulo: editTitle.trim(),
        descripcion: editDesc.trim(),
      };
      if (editRecipeId) {
        payload.receta_id = Number(editRecipeId);
      } else if (selected.photo.receta_id) {
        payload.clear_receta_id = true;
      }
      const updated = await photosApi.update(selected.photo.id, payload);
      await load();
      setSelected({
        key: `gallery-${updated.id}`,
        source: "gallery",
        titulo: updated.titulo || updated.receta_nombre || "Foto sin título",
        descripcion: updated.descripcion,
        imagen_url: updated.imagen_url,
        receta_id: updated.receta_id,
        receta_nombre: updated.receta_nombre,
        created_at: updated.created_at,
        photo: updated,
      });
      setEditingMeta(false);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo actualizar la foto",
      );
    } finally {
      setSavingMeta(false);
    }
  };

  const confirmDelete = async () => {
    if (!toDelete) return;
    setError(null);
    setDeleting(true);
    try {
      await photosApi.remove(toDelete.id);
      setToDelete(null);
      setSelected(null);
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
        title="Mis Fotos"
        subtitle="Galería de tus creaciones dulces y portadas de recetas"
        actions={
          <Button
            icon={<Plus className="w-4 h-4" />}
            onClick={() => setUploadOpen(true)}
          >
            Subir foto
          </Button>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="flex flex-wrap items-center gap-3">
        <SearchBar
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Buscar por título o receta..."
          aria-label="Buscar fotos"
          className="w-full sm:w-64"
        />

        <SegmentedControl<SourceFilter>
          aria-label="Filtrar origen de fotos"
          value={sourceFilter}
          onChange={setSourceFilter}
          options={[
            { value: "all", label: `Todas (${combined.length})` },
            { value: "gallery", label: "Galería" },
            { value: "covers", label: "Portadas" },
          ]}
        />
      </div>

      {loading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
          {[0, 1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-56 w-full rounded-card" />
          ))}
        </div>
      ) : filtered.length === 0 ? (
        <EmptyState
          icon={<Camera />}
          title="Aún no hay fotos"
          description={
            search || sourceFilter !== "all"
              ? "No se encontraron fotos con esos filtros."
              : "Sube fotos de tus postres terminados o agrega una portada a tus recetas."
          }
          action={
            !search &&
            sourceFilter !== "covers" && (
              <Button
                icon={<Plus className="w-4 h-4" />}
                onClick={() => setUploadOpen(true)}
              >
                Subir primera foto
              </Button>
            )
          }
        />
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
          {filtered.map((item) => (
            <button
              key={item.key}
              type="button"
              onClick={() => openLightbox(item)}
              className="hover-lift group text-left rounded-card border border-brand-light bg-surface/92 backdrop-blur-xs p-2.5 shadow-card hover:border-brand-medium cursor-pointer flex flex-col gap-2.5"
            >
              <div className="relative aspect-4/3 w-full overflow-hidden rounded-[calc(var(--r-card)-6px)] bg-surface-subtle">
                <img
                  src={mediaUrl(item.imagen_url)}
                  alt={item.titulo}
                  className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
                />
                <Badge
                  variant={item.source === "cover" ? "brand" : "accent"}
                  size="sm"
                  className="absolute top-2 right-2 backdrop-blur-xs shadow-card"
                >
                  {item.source === "cover" ? "Portada" : "Galería"}
                </Badge>
              </div>

              <div className="px-1 min-w-0">
                <p className="font-heading text-h3 text-txt-main truncate group-hover:text-brand-700 transition-colors">
                  {item.titulo}
                </p>
                {item.receta_nombre && item.source === "gallery" && (
                  <p className="text-caption text-txt-muted truncate mt-0.5">
                    {item.receta_nombre}
                  </p>
                )}
              </div>
            </button>
          ))}
        </div>
      )}

      <PhotoUploadModal
        open={uploadOpen}
        recipes={recipes}
        onClose={() => setUploadOpen(false)}
        onUpload={handleUpload}
      />

      <Modal
        open={Boolean(selected)}
        title={selected?.titulo ?? ""}
        subtitle={
          selected?.source === "cover"
            ? "Portada de receta"
            : selected?.receta_nombre
              ? `Asociada a: ${selected.receta_nombre}`
              : "Foto de galería"
        }
        onClose={() => {
          setSelected(null);
          setEditingMeta(false);
        }}
        size="lg"
      >
        {selected && (
          <div className="space-y-4">
            <div className="overflow-hidden rounded-card border border-brand-light bg-surface-subtle flex items-center justify-center">
              <img
                src={mediaUrl(selected.imagen_url)}
                alt={selected.titulo}
                className="max-h-[58vh] w-full object-contain"
              />
            </div>

            {editingMeta && selected.photo ? (
              <form onSubmit={handleSaveMeta} className="space-y-3.5 pt-1">
                <Field label="Título" htmlFor="edit-photo-title">
                  <Input
                    id="edit-photo-title"
                    type="text"
                    value={editTitle}
                    onChange={(e) => setEditTitle(e.target.value)}
                  />
                </Field>
                <Field label="Descripción" htmlFor="edit-photo-desc">
                  <Textarea
                    id="edit-photo-desc"
                    rows={2}
                    value={editDesc}
                    onChange={(e) => setEditDesc(e.target.value)}
                  />
                </Field>
                <Field label="Receta asociada" htmlFor="edit-photo-rec">
                  <Select
                    id="edit-photo-rec"
                    value={editRecipeId}
                    onChange={(e) => setEditRecipeId(e.target.value)}
                  >
                    <option value="">Sin receta asociada</option>
                    {recipes.map((rec) => (
                      <option key={rec.id} value={rec.id}>
                        {rec.nombre}
                      </option>
                    ))}
                  </Select>
                </Field>
                <div className="flex justify-end gap-2">
                  <Button
                    variant="secondary"
                    onClick={() => setEditingMeta(false)}
                  >
                    Cancelar
                  </Button>
                  <Button type="submit" loading={savingMeta}>
                    Guardar
                  </Button>
                </div>
              </form>
            ) : (
              <>
                {selected.descripcion && (
                  <p className="text-small text-txt-muted whitespace-pre-wrap">
                    {selected.descripcion}
                  </p>
                )}

                <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-brand-light">
                  {selected.receta_id ? (
                    <ButtonLink
                      to={`/recipes/${selected.receta_id}`}
                      variant="secondary"
                      size="sm"
                      icon={<BookOpen className="w-4 h-4" />}
                    >
                      Ver receta
                    </ButtonLink>
                  ) : (
                    <span />
                  )}

                  {selected.photo ? (
                    <div className="flex items-center gap-2">
                      <Button
                        size="sm"
                        variant="secondary"
                        icon={<Pencil className="w-4 h-4" />}
                        onClick={() => setEditingMeta(true)}
                      >
                        Editar datos
                      </Button>
                      <Button
                        size="sm"
                        variant="danger-outline"
                        icon={<Trash2 className="w-4 h-4" />}
                        onClick={() => setToDelete(selected.photo ?? null)}
                      >
                        Eliminar
                      </Button>
                    </div>
                  ) : (
                    selected.receta_id && (
                      <Link
                        to={`/recipes/${selected.receta_id}/edit`}
                        className="text-caption text-brand-700 hover:underline"
                      >
                        Cambiar portada en la receta →
                      </Link>
                    )
                  )}
                </div>
              </>
            )}
          </div>
        )}
      </Modal>

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar foto"
        message="¿Seguro que deseas eliminar esta foto de tu galería? También se borrará del almacenamiento local."
        loading={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
