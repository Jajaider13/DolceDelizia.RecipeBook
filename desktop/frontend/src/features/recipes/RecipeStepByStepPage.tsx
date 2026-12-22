import { useCallback, useEffect, useMemo, useState } from "react";
import { useParams, useSearchParams } from "react-router-dom";
import {
  ArrowLeft,
  ArrowRight,
  Check,
  CheckCircle2,
  CirclePlay,
  Layers,
  ListOrdered,
  Pencil,
  RotateCcw,
  Wheat,
} from "lucide-react";
import { ingredientsApi } from "../ingredients/api";
import type { Ingredient } from "../ingredients/types";
import { recipesApi } from "./api";
import type { Recipe, ScaledRecipe } from "./types";
import { cn } from "../../lib/cn";
import {
  Alert,
  Badge,
  Button,
  ButtonLink,
  Card,
  CardHeader,
  EmptyState,
  PageHeader,
  ProgressBar,
  Skeleton,
} from "../../components";

interface StepItem {
  key: string;
  section: string;
  isSubRecipe: boolean;
  stepNumber: number;
  instruccion: string;
}

interface IngredientCheckItem {
  key: string;
  label: string;
  amount: string;
  hint?: string;
}

async function collectSubRecipeSteps(
  recipe: Recipe,
  visited: Set<number>,
): Promise<StepItem[]> {
  if (!recipe.sub_recetas?.length) return [];

  const collected: StepItem[] = [];
  for (const sub of recipe.sub_recetas) {
    if (visited.has(sub.sub_receta_id)) continue;
    visited.add(sub.sub_receta_id);

    try {
      const subRec = await recipesApi.getById(sub.sub_receta_id);
      const deeper = await collectSubRecipeSteps(subRec, visited);
      collected.push(...deeper);

      for (const p of subRec.pasos ?? []) {
        collected.push({
          key: `sub-${subRec.id}-${p.orden}`,
          section: subRec.nombre,
          isSubRecipe: true,
          stepNumber: p.orden,
          instruccion: p.instruccion,
        });
      }
    } catch {
      // Si una sub-receta no se pudo cargar, continuamos con el resto.
    }
  }
  return collected;
}

export function RecipeStepByStepPage() {
  const { id } = useParams();
  const [searchParams] = useSearchParams();
  const factorParam = Number(searchParams.get("factor"));
  const activeFactor =
    Number.isFinite(factorParam) && factorParam > 0 ? factorParam : null;

  const [recipe, setRecipe] = useState<Recipe | null>(null);
  const [scaled, setScaled] = useState<ScaledRecipe | null>(null);
  const [ingredients, setIngredients] = useState<Ingredient[]>([]);
  const [steps, setSteps] = useState<StepItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [currentIndex, setCurrentIndex] = useState(0);
  const [finished, setFinished] = useState(false);
  const [checkedIngredients, setCheckedIngredients] = useState<Set<string>>(
    () => new Set(),
  );

  const ingredientMap = useMemo(() => {
    const map = new Map<number, string>();
    ingredients.forEach((i) => map.set(i.id, i.nombre));
    return map;
  }, [ingredients]);

  useEffect(() => {
    const load = async () => {
      if (!id) return;
      const recipeId = Number(id);
      setLoading(true);
      setError(null);
      setCurrentIndex(0);
      setFinished(false);
      setCheckedIngredients(new Set());

      try {
        const [rec, ings, scaledRes] = await Promise.all([
          recipesApi.getById(recipeId),
          ingredientsApi.list(),
          activeFactor
            ? recipesApi.scale(recipeId, { factor: activeFactor }).catch(() => null)
            : Promise.resolve(null),
        ]);

        const visited = new Set<number>([rec.id]);
        const subSteps = await collectSubRecipeSteps(rec, visited);
        const mainSteps: StepItem[] = (rec.pasos ?? []).map((p) => ({
          key: `main-${rec.id}-${p.orden}`,
          section: rec.nombre,
          isSubRecipe: false,
          stepNumber: p.orden,
          instruccion: p.instruccion,
        }));

        setRecipe(rec);
        setIngredients(ings);
        setScaled(scaledRes);
        setSteps([...subSteps, ...mainSteps]);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Error cargando el paso a paso",
        );
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [id, activeFactor]);

  const handleNext = useCallback(() => {
    if (steps.length === 0 || finished) return;
    if (currentIndex >= steps.length - 1) {
      setFinished(true);
    } else {
      setCurrentIndex((i) => Math.min(steps.length - 1, i + 1));
    }
  }, [steps.length, finished, currentIndex]);

  const handlePrev = useCallback(() => {
    if (steps.length === 0) return;
    if (finished) {
      setFinished(false);
      setCurrentIndex(steps.length - 1);
    } else {
      setCurrentIndex((i) => Math.max(0, i - 1));
    }
  }, [steps.length, finished]);

  const handleRestart = useCallback(() => {
    setCurrentIndex(0);
    setFinished(false);
  }, []);

  useEffect(() => {
    if (steps.length === 0) return;

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const target = (e.target ?? document.activeElement) as HTMLElement | null;
      if (
        target &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable)
      ) {
        return;
      }

      if (e.code === "Space" || e.key === " ") {
        e.preventDefault();
        handleNext();
      } else if (e.key === "ArrowRight") {
        e.preventDefault();
        handleNext();
      } else if (e.key === "ArrowLeft") {
        e.preventDefault();
        handlePrev();
      } else if (e.key === "r" || e.key === "R") {
        e.preventDefault();
        handleRestart();
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [steps.length, handleNext, handlePrev, handleRestart]);

  const ingredientChecklist = useMemo<IngredientCheckItem[]>(() => {
    if (scaled) {
      return scaled.ingredientes_consolidados.map((item) => ({
        key: `scaled-${item.ingrediente_id}`,
        label:
          ingredientMap.get(item.ingrediente_id) ??
          `Ingrediente #${item.ingrediente_id}`,
        amount: `${item.cantidad_total} ${item.unidad}`,
      }));
    }
    if (!recipe) return [];
    const direct: IngredientCheckItem[] = (recipe.ingredientes ?? []).map(
      (ing, idx) => ({
        key: `base-${ing.ingrediente_id}-${idx}`,
        label:
          ingredientMap.get(ing.ingrediente_id) ??
          `Ingrediente #${ing.ingrediente_id}`,
        amount: `${ing.cantidad} ${ing.unidad}`,
        hint: ing.notas,
      }),
    );
    const subs: IngredientCheckItem[] = (recipe.sub_recetas ?? []).map(
      (sub, idx) => ({
        key: `subrec-${sub.sub_receta_id}-${idx}`,
        label: `Sub-receta #${sub.sub_receta_id}`,
        amount: `${sub.cantidad}`,
        hint: sub.notas,
      }),
    );
    return [...direct, ...subs];
  }, [scaled, recipe, ingredientMap]);

  const toggleIngredient = (key: string) => {
    setCheckedIngredients((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  };

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-12 w-72" />
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
          <Skeleton className="lg:col-span-8 h-96 rounded-card" />
          <Skeleton className="lg:col-span-4 h-96 rounded-card" />
        </div>
      </div>
    );
  }

  if (!recipe) {
    return <Alert kind="danger">{error || "Receta no encontrada"}</Alert>;
  }

  const progressPct =
    steps.length === 0
      ? 0
      : finished
        ? 100
        : Math.round(((currentIndex + 1) / steps.length) * 100);

  const currentStep = steps[currentIndex];
  const isLastStep = currentIndex === steps.length - 1;

  return (
    <div className="space-y-6">
      <PageHeader
        title={recipe.nombre}
        subtitle={
          scaled
            ? `Modo paso a paso · Escala x${scaled.factor} (${scaled.rendimiento_esperado} ${scaled.unidad_rendimiento})`
            : `Modo paso a paso · Base ${recipe.rendimiento_base} ${recipe.unidad_rendimiento}`
        }
        backTo={`/recipes/${recipe.id}`}
        actions={
          steps.length > 0 && (
            <Button
              variant="secondary"
              icon={<RotateCcw className="w-4 h-4" />}
              onClick={handleRestart}
            >
              Reiniciar
            </Button>
          )
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      {steps.length === 0 ? (
        <EmptyState
          icon={<ListOrdered />}
          title="Esta receta aún no tiene pasos"
          description="Agrega instrucciones de preparación para poder seguirla paso a paso."
          action={
            <ButtonLink
              to={`/recipes/${recipe.id}/edit`}
              icon={<Pencil className="w-4 h-4" />}
            >
              Agregar pasos
            </ButtonLink>
          }
        />
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
          {/* Columna principal: Progreso + Paso activo */}
          <div className="lg:col-span-8 space-y-5">
            <Card className="space-y-3.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="font-heading text-h2 text-txt-main">
                  {finished
                    ? "¡Todos los pasos completados!"
                    : `Paso ${currentIndex + 1} de ${steps.length}`}
                </p>
                <Badge
                  variant={finished ? "success" : "brand"}
                  className="font-mono"
                >
                  {progressPct}%
                </Badge>
              </div>

              <ProgressBar
                value={progressPct}
                tone={finished ? "success" : "brand"}
                label="Progreso de la receta"
              />

              <div className="flex flex-wrap items-center gap-1.5 pt-1">
                {steps.map((s, idx) => {
                  const done = finished || idx < currentIndex;
                  const active = !finished && idx === currentIndex;
                  return (
                    <button
                      key={s.key}
                      type="button"
                      onClick={() => {
                        setFinished(false);
                        setCurrentIndex(idx);
                      }}
                      aria-label={`Ir al paso ${idx + 1}`}
                      aria-current={active ? "step" : undefined}
                      className={cn(
                        "inline-flex items-center justify-center min-w-8 h-8 px-2 rounded-control text-caption font-medium transition-all duration-150 cursor-pointer",
                        active && "bg-brand-gradient text-white shadow-card",
                        done &&
                          !active &&
                          "bg-success-bg text-success border border-success-border",
                        !done &&
                          !active &&
                          "bg-surface-subtle text-txt-muted border border-brand-light hover:text-txt-main",
                      )}
                    >
                      {done && !active ? (
                        <Check className="w-3.5 h-3.5" aria-hidden />
                      ) : (
                        idx + 1
                      )}
                    </button>
                  );
                })}
              </div>
            </Card>

            {finished ? (
              <Card tone="mint" className="p-6 md:p-8 text-center space-y-5">
                <div className="mx-auto flex items-center justify-center w-16 h-16 rounded-panel bg-mint-200/80 text-mint-700">
                  <CheckCircle2 className="w-9 h-9" aria-hidden />
                </div>
                <div className="space-y-1.5">
                  <h2 className="font-heading text-title text-txt-main">
                    ¡Receta completada!
                  </h2>
                  <p className="text-body text-txt-muted max-w-md mx-auto">
                    Completaste los {steps.length} paso
                    {steps.length === 1 ? "" : "s"} de{" "}
                    <strong className="text-txt-main">{recipe.nombre}</strong>.
                  </p>
                </div>
                <div className="flex flex-wrap items-center justify-center gap-3 pt-2">
                  <Button
                    variant="secondary"
                    icon={<RotateCcw className="w-4 h-4" />}
                    onClick={handleRestart}
                  >
                    Repetir paso a paso
                  </Button>
                  <ButtonLink
                    to={`/recipes/${recipe.id}`}
                    variant="secondary"
                    icon={<ArrowLeft className="w-4 h-4" />}
                  >
                    Volver a la receta
                  </ButtonLink>
                  <ButtonLink
                    to="/executions"
                    variant="primary"
                    icon={<CirclePlay className="w-4 h-4" />}
                  >
                    Ir a Producción
                  </ButtonLink>
                </div>
              </Card>
            ) : (
              <Card className="p-6 md:p-8 space-y-8">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant="brand">Paso {currentIndex + 1}</Badge>
                  {currentStep.isSubRecipe && (
                    <Badge variant="sky" icon={<Layers />}>
                      Sub-receta: {currentStep.section}
                    </Badge>
                  )}
                </div>

                <div className="min-h-36 flex items-center">
                  <p className="font-heading text-xl md:text-2xl leading-relaxed text-txt-main whitespace-pre-wrap">
                    {currentStep.instruccion}
                  </p>
                </div>

                <div className="space-y-4 pt-4 border-t border-brand-light">
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <Button
                      variant="secondary"
                      disabled={currentIndex === 0}
                      icon={<ArrowLeft className="w-4 h-4" />}
                      onClick={handlePrev}
                    >
                      Anterior
                    </Button>

                    <Button
                      variant={isLastStep ? "success" : "primary"}
                      icon={
                        isLastStep ? (
                          <CheckCircle2 className="w-4 h-4" />
                        ) : (
                          <ArrowRight className="w-4 h-4" />
                        )
                      }
                      onClick={handleNext}
                    >
                      {isLastStep ? "Finalizar receta" : "Siguiente paso"}
                    </Button>
                  </div>

                  <p className="text-caption text-txt-muted flex flex-wrap items-center justify-center gap-x-3 gap-y-1">
                    <span>
                      <kbd className="font-mono rounded-badge bg-surface-subtle border border-brand-light px-1.5 py-0.5 text-txt-main">
                        Espacio
                      </kbd>{" "}
                      o{" "}
                      <kbd className="font-mono rounded-badge bg-surface-subtle border border-brand-light px-1.5 py-0.5 text-txt-main">
                        →
                      </kbd>{" "}
                      Siguiente
                    </span>
                    <span>
                      <kbd className="font-mono rounded-badge bg-surface-subtle border border-brand-light px-1.5 py-0.5 text-txt-main">
                        ←
                      </kbd>{" "}
                      Anterior
                    </span>
                    <span>
                      <kbd className="font-mono rounded-badge bg-surface-subtle border border-brand-light px-1.5 py-0.5 text-txt-main">
                        R
                      </kbd>{" "}
                      Reiniciar
                    </span>
                  </p>
                </div>
              </Card>
            )}
          </div>

          {/* Columna derecha: Mise en place marcable + Lista rápida de pasos */}
          <div className="lg:col-span-4 space-y-5">
            <Card>
              <CardHeader
                title={
                  scaled ? "Mise en place (escalado)" : "Ingredientes base"
                }
                icon={<Wheat />}
                iconTone="mint"
                action={
                  ingredientChecklist.length > 0 ? (
                    <Badge variant="subtle" size="sm" className="font-mono">
                      {checkedIngredients.size}/{ingredientChecklist.length}
                    </Badge>
                  ) : undefined
                }
              />
              {ingredientChecklist.length === 0 ? (
                <p className="text-small text-txt-muted">
                  Sin ingredientes registrados.
                </p>
              ) : (
                <ul className="space-y-1.5">
                  {ingredientChecklist.map((item) => {
                    const checked = checkedIngredients.has(item.key);
                    return (
                      <li key={item.key}>
                        <button
                          type="button"
                          onClick={() => toggleIngredient(item.key)}
                          aria-pressed={checked}
                          className={cn(
                            "w-full flex items-center justify-between gap-2.5 rounded-control px-2.5 py-2 text-left text-small transition-colors cursor-pointer",
                            checked
                              ? "bg-success-bg/60 text-txt-muted line-through"
                              : "hover:bg-surface-subtle text-txt-main",
                          )}
                        >
                          <span className="flex items-center gap-2 min-w-0">
                            <span
                              className={cn(
                                "flex items-center justify-center w-4 h-4 rounded-badge border shrink-0 transition-colors",
                                checked
                                  ? "bg-success border-success text-white"
                                  : "border-brand-medium bg-surface",
                              )}
                            >
                              {checked && <Check className="w-3 h-3" aria-hidden />}
                            </span>
                            <span className="truncate">{item.label}</span>
                          </span>
                          <span className="font-mono text-caption shrink-0">
                            {item.amount}
                          </span>
                        </button>
                      </li>
                    );
                  })}
                </ul>
              )}
            </Card>

            <Card tone="cream">
              <CardHeader
                title="Todos los pasos"
                icon={<ListOrdered />}
                iconTone="cream"
              />
              <ol className="space-y-1.5 max-h-80 overflow-y-auto pr-1">
                {steps.map((s, idx) => {
                  const done = finished || idx < currentIndex;
                  const active = !finished && idx === currentIndex;
                  return (
                    <li key={s.key}>
                      <button
                        type="button"
                        onClick={() => {
                          setFinished(false);
                          setCurrentIndex(idx);
                        }}
                        className={cn(
                          "w-full flex items-start gap-2.5 rounded-control px-2.5 py-2 text-left text-caption transition-colors cursor-pointer",
                          active
                            ? "bg-surface border border-brand-medium text-txt-main font-medium shadow-card"
                            : "text-txt-muted hover:bg-surface/60 hover:text-txt-main",
                        )}
                      >
                        <span
                          className={cn(
                            "flex items-center justify-center w-5 h-5 rounded-badge text-[11px] font-heading shrink-0 mt-0.5",
                            active
                              ? "bg-brand-gradient text-white"
                              : done
                                ? "bg-success-bg text-success"
                                : "bg-surface-subtle text-txt-muted",
                          )}
                        >
                          {done && !active ? (
                            <Check className="w-3 h-3" aria-hidden />
                          ) : (
                            idx + 1
                          )}
                        </span>
                        <span className="line-clamp-2 min-w-0">
                          {s.isSubRecipe && (
                            <span className="text-sky-700 font-medium">
                              [{s.section}]{" "}
                            </span>
                          )}
                          {s.instruccion}
                        </span>
                      </button>
                    </li>
                  );
                })}
              </ol>
            </Card>
          </div>
        </div>
      )}
    </div>
  );
}
