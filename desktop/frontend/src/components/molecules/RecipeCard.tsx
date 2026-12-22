import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { Clock, EllipsisVertical, Heart, Pencil, Trash2, Wheat } from "lucide-react";
import type { Recipe } from "../../features/recipes/types";
import { recipeVisual } from "../../lib/recipeVisuals";
import { mediaUrl } from "../../api/client";
import { Badge } from "../atoms/Badge";
import { BotanicalDecor } from "../atoms/Decor";
import { cn } from "../../lib/cn";

interface RecipeCardProps {
  recipe: Recipe;
  onDelete?: (r: Recipe) => void;
  onToggleFavorite?: (r: Recipe) => void;
}

export function RecipeCard({ recipe, onDelete, onToggleFavorite }: RecipeCardProps) {
  const { icon: Icon, gradient, iconColor, badge } = recipeVisual(recipe.clasificacion);
  const [menu, setMenu] = useState(false);
  const [imgError, setImgError] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    setImgError(false);
  }, [recipe.imagen_url]);

  useEffect(() => {
    if (!menu) return;
    const close = (e: MouseEvent) => {
      if (!ref.current?.contains(e.target as Node)) setMenu(false);
    };
    document.addEventListener("mousedown", close);
    return () => document.removeEventListener("mousedown", close);
  }, [menu]);

  const showPhoto = Boolean(recipe.imagen_url) && !imgError;

  return (
    <article className="hover-lift group relative flex flex-col rounded-card border border-brand-light bg-surface/92 backdrop-blur-xs p-3 shadow-card hover:border-brand-medium">
      <Link
        to={`/recipes/${recipe.id}`}
        className={cn(
          "relative block aspect-16/10 overflow-hidden rounded-[calc(var(--r-card)-6px)] bg-linear-to-br",
          gradient,
        )}
        aria-label={`Ver ${recipe.nombre}`}
      >
        {showPhoto ? (
          <img
            src={mediaUrl(recipe.imagen_url)}
            alt={recipe.nombre}
            onError={() => setImgError(true)}
            className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
          />
        ) : (
          <>
            <BotanicalDecor
              variant="cardCorner"
              className="absolute -right-5 -bottom-5 w-[72%] h-[72%] object-contain object-right-bottom opacity-65 dark:opacity-60 transition-transform duration-500 group-hover:scale-105"
            />
            <span className={cn("absolute inset-0 flex items-center justify-center", iconColor)}>
              <Icon className="w-12 h-12 stroke-[1.35] transition-transform duration-300 group-hover:scale-110 drop-shadow-xs" />
            </span>
          </>
        )}
        {onToggleFavorite && (
          <button
            type="button"
            aria-label={recipe.es_favorita ? "Quitar de favoritos" : "Agregar a favoritos"}
            aria-pressed={Boolean(recipe.es_favorita)}
            onClick={(e) => {
              e.preventDefault();
              e.stopPropagation();
              onToggleFavorite(recipe);
            }}
            className={cn(
              "absolute top-2 left-2 z-10 flex items-center justify-center w-8 h-8 rounded-pill backdrop-blur-xs shadow-card cursor-pointer transition-transform duration-150 hover:scale-110 active:scale-125",
              recipe.es_favorita
                ? "bg-surface/90 text-berry-500"
                : "bg-surface/80 text-txt-muted hover:text-berry-500",
            )}
          >
            <Heart
              className={cn("w-4 h-4", recipe.es_favorita && "fill-current")}
              aria-hidden
            />
          </button>
        )}
        <Badge
          variant={badge}
          className="absolute top-2 right-2 capitalize backdrop-blur-xs shadow-card"
        >
          {recipe.clasificacion}
        </Badge>
      </Link>

      <div className="flex items-start justify-between gap-2 pt-3 px-1.5">
        <div className="min-w-0">
          <h3 className="font-heading text-h2 truncate group-hover:text-brand-700 transition-colors">
            <Link to={`/recipes/${recipe.id}`}>{recipe.nombre}</Link>
          </h3>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 mt-1 text-caption text-txt-muted">
            <span className="inline-flex items-center gap-1">
              <Clock className="w-3.5 h-3.5 text-brand-500" aria-hidden />
              {recipe.rendimiento_base} {recipe.unidad_rendimiento}
            </span>
            {recipe.ingredientes && (
              <span className="inline-flex items-center gap-1">
                <Wheat className="w-3.5 h-3.5 text-mint-500" aria-hidden />
                {recipe.ingredientes.length} ingr.
              </span>
            )}
          </div>
        </div>

        <div ref={ref} className="relative shrink-0">
          <button
            type="button"
            aria-label={`Opciones de ${recipe.nombre}`}
            aria-expanded={menu}
            onClick={() => setMenu((v) => !v)}
            className="flex items-center justify-center w-8 h-8 rounded-control text-txt-muted hover:bg-brand-100 hover:text-brand-700 cursor-pointer"
          >
            <EllipsisVertical className="w-4 h-4" />
          </button>
          {menu && (
            <div className="absolute right-0 bottom-full mb-1 z-20 w-36 rounded-control border border-brand-medium/50 bg-surface-elevated p-1 shadow-soft">
              <Link
                to={`/recipes/${recipe.id}/edit`}
                className="flex items-center gap-2 rounded-control px-3 py-1.5 text-small hover:bg-brand-100"
              >
                <Pencil className="w-4 h-4" aria-hidden /> Editar
              </Link>
              {onDelete && (
                <button
                  type="button"
                  onClick={() => {
                    setMenu(false);
                    onDelete(recipe);
                  }}
                  className="flex w-full items-center gap-2 rounded-control px-3 py-1.5 text-small text-danger hover:bg-danger-bg cursor-pointer"
                >
                  <Trash2 className="w-4 h-4" aria-hidden /> Eliminar
                </button>
              )}
            </div>
          )}
        </div>
      </div>
    </article>
  );
}
