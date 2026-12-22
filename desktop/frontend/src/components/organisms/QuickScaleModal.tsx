import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { ArrowRight, BookOpen, Plus } from "lucide-react";
import { recipesApi } from "../../features/recipes/api";
import type { Recipe } from "../../features/recipes/types";
import { recipeVisual } from "../../lib/recipeVisuals";
import { Modal } from "../molecules/Modal";
import { SearchBar } from "../molecules/Controls";
import { Alert, EmptyState } from "../molecules/Feedback";
import { Badge } from "../atoms/Badge";
import { ButtonLink } from "../atoms/Button";
import { Skeleton } from "../atoms/Feedback";

interface QuickScaleModalProps {
  open: boolean;
  onClose: () => void;
}

export function QuickScaleModal({ open, onClose }: QuickScaleModalProps) {
  const navigate = useNavigate();
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setQuery("");
    setError(null);
    setLoading(true);
    recipesApi
      .list()
      .then(setRecipes)
      .catch((err) =>
        setError(err instanceof Error ? err.message : "Error cargando recetas"),
      )
      .finally(() => setLoading(false));
  }, [open]);

  const filtered = recipes.filter((r) =>
    r.nombre.toLowerCase().includes(query.toLowerCase()),
  );

  const pick = (id: number) => {
    onClose();
    navigate(`/recipes/${id}`);
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Escalar receta"
      subtitle="Elige una receta para abrir su escalador de tanda"
      size="md"
    >
      <div className="space-y-3">
        {error && <Alert kind="danger">{error}</Alert>}

        <SearchBar
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Buscar receta por nombre..."
          aria-label="Buscar receta para escalar"
        />

        <div className="max-h-72 overflow-y-auto space-y-1.5 pr-0.5">
          {loading ? (
            [0, 1, 2].map((i) => <Skeleton key={i} className="h-12 w-full" />)
          ) : filtered.length === 0 ? (
            <EmptyState
              icon={<BookOpen />}
              title={query ? "Sin coincidencias" : "No hay recetas aún"}
              description={
                query
                  ? "Intenta con otro nombre."
                  : "Crea tu primera receta para poder escalarla."
              }
              action={
                !query && (
                  <ButtonLink
                    to="/recipes/new"
                    onClick={onClose}
                    icon={<Plus className="w-4 h-4" />}
                  >
                    Nueva receta
                  </ButtonLink>
                )
              }
            />
          ) : (
            filtered.map((rec) => {
              const vis = recipeVisual(rec.clasificacion);
              const Icon = vis.icon;
              return (
                <button
                  key={rec.id}
                  type="button"
                  onClick={() => pick(rec.id)}
                  className="w-full flex items-center gap-3 rounded-control border border-brand-light bg-surface px-3 py-2.5 text-left hover:border-brand-medium hover:bg-brand-50 transition-colors cursor-pointer"
                >
                  <span className="flex items-center justify-center w-9 h-9 rounded-control bg-brand-100 text-brand-700 shrink-0">
                    <Icon className="w-4 h-4" aria-hidden />
                  </span>
                  <div className="min-w-0 flex-1">
                    <p className="text-small font-medium text-txt-main truncate">
                      {rec.nombre}
                    </p>
                    <p className="text-caption text-txt-muted font-mono">
                      Base: {rec.rendimiento_base} {rec.unidad_rendimiento}
                    </p>
                  </div>
                  <Badge variant={vis.badge} className="capitalize shrink-0">
                    {rec.clasificacion}
                  </Badge>
                  <ArrowRight className="w-4 h-4 text-txt-muted shrink-0" aria-hidden />
                </button>
              );
            })
          )}
        </div>
      </div>
    </Modal>
  );
}
