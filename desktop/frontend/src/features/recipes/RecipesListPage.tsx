import { useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import {
  BookOpen,
  Heart,
  LayoutGrid,
  List,
  Pencil,
  Plus,
  Scale,
  Trash2,
} from "lucide-react";
import { recipesApi } from "./api";
import type { Recipe } from "./types";
import { recipeVisual } from "../../lib/recipeVisuals";
import {
  Alert,
  Badge,
  Button,
  ButtonLink,
  ConfirmDialog,
  DataTable,
  EmptyState,
  IconButton,
  PageHeader,
  RecipeCard,
  SearchBar,
  SegmentedControl,
  Select,
  Skeleton,
  Td,
  Tr,
} from "../../components";

export function RecipesListPage() {
  const [params, setParams] = useSearchParams();
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [search, setSearch] = useState(params.get("q") ?? "");
  const [clasificacion, setClasificacion] = useState("");
  const [onlyFavorites, setOnlyFavorites] = useState(false);
  const [view, setView] = useState<"grid" | "table">("grid");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [toDelete, setToDelete] = useState<Recipe | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    const q = params.get("q");
    if (q !== null) setSearch(q);
  }, [params]);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await recipesApi.list(clasificacion, onlyFavorites || undefined);
      setRecipes(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error cargando recetas");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, [clasificacion, onlyFavorites]);

  const handleToggleFavorite = async (rec: Recipe) => {
    const nextFav = !rec.es_favorita;
    setRecipes((prev) => {
      if (onlyFavorites && !nextFav) {
        return prev.filter((item) => item.id !== rec.id);
      }
      return prev.map((item) =>
        item.id === rec.id ? { ...item, es_favorita: nextFav } : item,
      );
    });
    try {
      await recipesApi.setFavorite(rec.id, nextFav);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo actualizar favorito",
      );
      await load();
    }
  };

  const confirmDelete = async () => {
    if (!toDelete) return;
    setError(null);
    setDeleting(true);
    try {
      await recipesApi.remove(toDelete.id);
      setToDelete(null);
      await load();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo eliminar la receta",
      );
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  const filtered = recipes.filter((r) =>
    r.nombre.toLowerCase().includes(search.toLowerCase()),
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Mis Recetas"
        subtitle="Catálogo de preparaciones y sub-recetas"
        actions={
          <ButtonLink to="/recipes/new" icon={<Plus className="w-4 h-4" />}>
            Nueva receta
          </ButtonLink>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="flex flex-wrap items-center gap-3">
        <SearchBar
          value={search}
          onChange={(e) => {
            setSearch(e.target.value);
            if (params.has("q")) setParams({}, { replace: true });
          }}
          placeholder="Filtrar por nombre..."
          aria-label="Filtrar recetas"
          className="w-full sm:w-64"
        />

        <Select
          aria-label="Clasificación"
          value={clasificacion}
          onChange={(e) => setClasificacion(e.target.value)}
          className="w-auto min-w-48"
        >
          <option value="">Todas las clasificaciones</option>
          <option value="pasteleria">Pastelería</option>
          <option value="panaderia">Panadería</option>
          <option value="rellenos">Rellenos</option>
          <option value="coberturas">Coberturas</option>
          <option value="masas">Masas</option>
        </Select>

        <Button
          variant={onlyFavorites ? "primary" : "secondary"}
          icon={
            <Heart
              className={`w-4 h-4 ${onlyFavorites ? "fill-current" : "text-berry-500"}`}
            />
          }
          onClick={() => setOnlyFavorites((v) => !v)}
          aria-pressed={onlyFavorites}
        >
          Favoritas
        </Button>

        <SegmentedControl<"grid" | "table">
          aria-label="Vista"
          value={view}
          onChange={setView}
          options={[
            { value: "grid", label: <><LayoutGrid className="w-3.5 h-3.5" /> Tarjetas</> },
            { value: "table", label: <><List className="w-3.5 h-3.5" /> Tabla</> },
          ]}
        />
      </div>

      {view === "grid" ? (
        loading ? (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-52 w-full rounded-card" />
            ))}
          </div>
        ) : filtered.length === 0 ? (
          <EmptyState
            icon={<BookOpen />}
            title="No hay recetas"
            description={
              search || clasificacion
                ? "Prueba ajustando los filtros de búsqueda."
                : "Agrega tu primera receta para empezar tu recetario."
            }
            action={
              <ButtonLink to="/recipes/new" icon={<Plus className="w-4 h-4" />}>
                Nueva receta
              </ButtonLink>
            }
          />
        ) : (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
            {filtered.map((rec) => (
              <RecipeCard
                key={rec.id}
                recipe={rec}
                onDelete={setToDelete}
                onToggleFavorite={handleToggleFavorite}
              />
            ))}
          </div>
        )
      ) : (
        <DataTable
          headers={[
            { label: "Nombre" },
            { label: "Clasificación" },
            { label: "Rendimiento base" },
            { label: "Acciones", align: "right" },
          ]}
          loading={loading}
          isEmpty={filtered.length === 0}
          emptyContent={
            <EmptyState
              icon={<BookOpen />}
              title="No hay recetas registradas"
              description="Crea una nueva receta para verla aquí."
            />
          }
        >
          {filtered.map((rec) => {
            const vis = recipeVisual(rec.clasificacion);
            return (
              <Tr key={rec.id}>
                <Td className="font-medium">
                  <Link
                    to={`/recipes/${rec.id}`}
                    className="hover:text-brand-700 hover:underline"
                  >
                    {rec.nombre}
                  </Link>
                </Td>
                <Td>
                  <Badge variant={vis.badge} className="capitalize">
                    {rec.clasificacion}
                  </Badge>
                </Td>
                <Td className="text-txt-muted font-mono">
                  {rec.rendimiento_base} {rec.unidad_rendimiento}
                </Td>
                <Td className="text-right">
                  <div className="inline-flex items-center gap-1">
                    <IconButton
                      size="sm"
                      aria-label={
                        rec.es_favorita
                          ? `Quitar ${rec.nombre} de favoritos`
                          : `Agregar ${rec.nombre} a favoritos`
                      }
                      title={rec.es_favorita ? "Quitar de favoritos" : "Favorito"}
                      onClick={() => handleToggleFavorite(rec)}
                      className={rec.es_favorita ? "text-berry-500" : undefined}
                    >
                      <Heart
                        className={`w-4 h-4 ${rec.es_favorita ? "fill-current" : ""}`}
                      />
                    </IconButton>
                    <Link
                      to={`/recipes/${rec.id}`}
                      aria-label={`Ver y escalar ${rec.nombre}`}
                      title="Ver y escalar"
                      className="inline-flex items-center justify-center w-8 h-8 rounded-control text-txt-muted hover:bg-sky-100 hover:text-sky-700 transition-colors"
                    >
                      <Scale className="w-4 h-4" />
                    </Link>
                    <Link
                      to={`/recipes/${rec.id}/edit`}
                      aria-label={`Editar ${rec.nombre}`}
                      title="Editar"
                      className="inline-flex items-center justify-center w-8 h-8 rounded-control text-txt-muted hover:bg-brand-100 hover:text-brand-700 transition-colors"
                    >
                      <Pencil className="w-4 h-4" />
                    </Link>
                    <IconButton
                      size="sm"
                      variant="danger"
                      aria-label={`Eliminar ${rec.nombre}`}
                      title="Eliminar"
                      onClick={() => setToDelete(rec)}
                    >
                      <Trash2 className="w-4 h-4" />
                    </IconButton>
                  </div>
                </Td>
              </Tr>
            );
          })}
        </DataTable>
      )}

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar receta"
        message={
          <>
            ¿Seguro que deseas eliminar <strong>{toDelete?.nombre}</strong>? Esta
            acción no se puede deshacer.
          </>
        }
        loading={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
