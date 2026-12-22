import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import {
  BookOpen,
  Heart,
  Layers,
  ListOrdered,
  Package,
  Pencil,
  Play,
  Scale,
  ShoppingCart,
  Wheat,
} from "lucide-react";
import { ingredientsApi } from "../ingredients/api";
import type { Ingredient } from "../ingredients/types";
import { executionsApi } from "../executions/api";
import { pantryApi } from "../pantry/api";
import type { PantryItem } from "../pantry/types";
import { evaluateRecipeStock } from "../../lib/stockCheck";
import { recipesApi } from "./api";
import type { Recipe, ScaledRecipe, ScaledSubRecipe } from "./types";
import { recipeVisual } from "../../lib/recipeVisuals";
import { mediaUrl } from "../../api/client";
import {
  Alert,
  Badge,
  Button,
  ButtonLink,
  Card,
  CardHeader,
  Input,
  KeyValueRow,
  NumberInput,
  PageHeader,
  SegmentedControl,
  Skeleton,
} from "../../components";

function countSubRecipes(subs?: ScaledSubRecipe[]): number {
  if (!subs?.length) return 0;
  return subs.reduce(
    (acc, sub) => acc + 1 + countSubRecipes(sub.sub_recetas),
    0,
  );
}

function SubRecipeBreakdownList({
  subs,
  ingredientMap,
  depth = 0,
}: {
  subs: ScaledSubRecipe[];
  ingredientMap: Map<number, string>;
  depth?: number;
}) {
  return (
    <div className={depth > 0 ? "mt-2 pl-3 border-l-2 border-sky-300/70 space-y-2" : "space-y-2"}>
      {subs.map((sub) => (
        <div
          key={`${depth}-${sub.sub_receta_id}`}
          className="rounded-control bg-sky-50 border border-sky-200 p-3 text-caption space-y-1"
        >
          <div className="flex justify-between font-medium text-txt-main gap-2">
            <span className="truncate">{sub.nombre}</span>
            <span className="font-mono text-sky-700 shrink-0">
              {sub.cantidad_objetivo} (x{sub.factor})
            </span>
          </div>
          {sub.ingredientes?.map((si, idx) => (
            <div key={idx} className="flex justify-between text-txt-muted gap-2">
              <span className="truncate">
                · {ingredientMap.get(si.ingrediente_id) ?? `#${si.ingrediente_id}`}
              </span>
              <span className="font-mono shrink-0">
                {si.cantidad} {si.unidad}
              </span>
            </div>
          ))}
          {Boolean(sub.sub_recetas?.length) && (
            <SubRecipeBreakdownList
              subs={sub.sub_recetas!}
              ingredientMap={ingredientMap}
              depth={depth + 1}
            />
          )}
        </div>
      ))}
    </div>
  );
}

export function RecipeDetailScalePage() {
  const { id } = useParams();
  const navigate = useNavigate();

  const [recipe, setRecipe] = useState<Recipe | null>(null);
  const [ingredients, setIngredients] = useState<Ingredient[]>([]);
  const [pantryItems, setPantryItems] = useState<PantryItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [mode, setMode] = useState<"target_yield" | "factor">("target_yield");
  const [value, setValue] = useState<number | undefined>(1);
  const [scaled, setScaled] = useState<ScaledRecipe | null>(null);
  const [scaling, setScaling] = useState(false);

  const [execNotes, setExecNotes] = useState("");
  const [starting, setStarting] = useState(false);
  const [togglingFav, setTogglingFav] = useState(false);

  const ingredientMap = useMemo(() => {
    const map = new Map<number, string>();
    ingredients.forEach((i) => map.set(i.id, i.nombre));
    return map;
  }, [ingredients]);

  useEffect(() => {
    const load = async () => {
      if (!id) return;
      setLoading(true);
      setError(null);
      try {
        const [rec, ings, pantry] = await Promise.all([
          recipesApi.getById(Number(id)),
          ingredientsApi.list(),
          pantryApi.list(),
        ]);
        setRecipe(rec);
        setIngredients(ings);
        setPantryItems(pantry);
        setValue(rec.rendimiento_base);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Error cargando receta");
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [id]);

  const subRecipesTotalCount = useMemo(
    () => countSubRecipes(scaled?.desglose.sub_recetas),
    [scaled],
  );

  const stockCheck = useMemo(() => {
    if (!scaled) return null;
    return evaluateRecipeStock(
      scaled.ingredientes_consolidados,
      ingredientMap,
      pantryItems,
    );
  }, [scaled, ingredientMap, pantryItems]);

  const handleScale = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!recipe) return;
    if (!value || value <= 0) {
      setError("Ingresa un valor mayor a 0 para calcular el escalado.");
      return;
    }
    setError(null);
    setScaling(true);
    try {
      const payload =
        mode === "target_yield" ? { target_yield: value } : { factor: value };
      const res = await recipesApi.scale(recipe.id, payload);
      setScaled(res);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error calculando escalado",
      );
    } finally {
      setScaling(false);
    }
  };

  const handleStartExecution = async () => {
    if (!recipe) return;
    if (!value || value <= 0) {
      setError("Ingresa un valor mayor a 0 antes de iniciar producción.");
      return;
    }
    setError(null);
    setStarting(true);
    try {
      const payload =
        mode === "target_yield"
          ? { target_yield: value, notas: execNotes.trim() }
          : { factor: value, notas: execNotes.trim() };
      await executionsApi.start(recipe.id, payload);
      navigate("/executions");
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error iniciando ejecución",
      );
    } finally {
      setStarting(false);
    }
  };

  const handleToggleFavorite = async () => {
    if (!recipe) return;
    setError(null);
    setTogglingFav(true);
    try {
      const updated = await recipesApi.setFavorite(recipe.id, !recipe.es_favorita);
      setRecipe(updated);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo actualizar favorito",
      );
    } finally {
      setTogglingFav(false);
    }
  };

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-12 w-72" />
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
          <Skeleton className="lg:col-span-7 h-80 rounded-card" />
          <Skeleton className="lg:col-span-5 h-80 rounded-card" />
        </div>
      </div>
    );
  }

  if (!recipe) {
    return <Alert kind="danger">{error || "Receta no encontrada"}</Alert>;
  }

  const vis = recipeVisual(recipe.clasificacion);
  const stepByStepPath = scaled
    ? `/recipes/${recipe.id}/steps?factor=${scaled.factor}`
    : `/recipes/${recipe.id}/steps`;

  return (
    <div className="space-y-6">
      <PageHeader
        title={recipe.nombre}
        subtitle={`Base: ${recipe.rendimiento_base} ${recipe.unidad_rendimiento}`}
        backTo="/recipes"
        actions={
          <>
            <Badge variant={vis.badge} className="capitalize">
              {recipe.clasificacion}
            </Badge>
            <ButtonLink
              to={stepByStepPath}
              variant="primary"
              icon={<ListOrdered className="w-4 h-4" />}
            >
              Paso a paso
            </ButtonLink>
            <Button
              variant={recipe.es_favorita ? "primary" : "secondary"}
              loading={togglingFav}
              icon={
                <Heart
                  className={`w-4 h-4 ${recipe.es_favorita ? "fill-current" : "text-berry-500"}`}
                />
              }
              onClick={handleToggleFavorite}
              aria-pressed={Boolean(recipe.es_favorita)}
            >
              {recipe.es_favorita ? "Favorita" : "Favorito"}
            </Button>
            <ButtonLink
              to={`/recipes/${recipe.id}/edit`}
              variant="secondary"
              icon={<Pencil className="w-4 h-4" />}
            >
              Editar
            </ButtonLink>
          </>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        {/* Columna izquierda: Ficha base */}
        <div className="lg:col-span-7 space-y-5">
          {recipe.imagen_url && (
            <Card padded={false} className="overflow-hidden">
              <img
                src={mediaUrl(recipe.imagen_url)}
                alt={recipe.nombre}
                className="w-full h-64 sm:h-72 object-cover block"
              />
            </Card>
          )}

          {recipe.descripcion && (
            <Card tone="cream">
              <div className="flex items-start gap-2.5 text-small text-txt-main">
                <BookOpen className="w-4 h-4 mt-0.5 text-accent-700 shrink-0" aria-hidden />
                <p>{recipe.descripcion}</p>
              </div>
            </Card>
          )}

          <Card>
            <CardHeader
              title="Ingredientes directos"
              icon={<Wheat />}
              iconTone="mint"
            />
            {!recipe.ingredientes?.length ? (
              <p className="text-small text-txt-muted">Sin ingredientes directos.</p>
            ) : (
              <ul>
                {recipe.ingredientes.map((ing, i) => (
                  <KeyValueRow
                    key={i}
                    label={
                      ingredientMap.get(ing.ingrediente_id) ??
                      `Ingrediente #${ing.ingrediente_id}`
                    }
                    hint={ing.notas ? `(${ing.notas})` : undefined}
                    value={`${ing.cantidad} ${ing.unidad}`}
                  />
                ))}
              </ul>
            )}
          </Card>

          {Boolean(recipe.sub_recetas?.length) && (
            <Card tone="sky">
              <CardHeader
                title="Sub-recetas"
                icon={<Layers />}
                iconTone="sky"
              />
              <ul>
                {recipe.sub_recetas?.map((sub, i) => (
                  <KeyValueRow
                    key={i}
                    label={
                      <Link
                        to={`/recipes/${sub.sub_receta_id}`}
                        className="text-sky-700 hover:underline font-medium"
                      >
                        Sub-receta #{sub.sub_receta_id}
                      </Link>
                    }
                    hint={sub.notas ? `(${sub.notas})` : undefined}
                    value={sub.cantidad}
                  />
                ))}
              </ul>
            </Card>
          )}

          <Card>
            <CardHeader
              title="Pasos de preparación"
              icon={<ListOrdered />}
              iconTone="cream"
              action={
                Boolean(recipe.pasos?.length) && (
                  <ButtonLink
                    to={stepByStepPath}
                    variant="accent"
                    size="sm"
                    icon={<Play className="w-3.5 h-3.5" />}
                  >
                    Seguir paso a paso
                  </ButtonLink>
                )
              }
            />
            {!recipe.pasos?.length ? (
              <p className="text-small text-txt-muted">Sin pasos registrados.</p>
            ) : (
              <ol className="space-y-2.5">
                {recipe.pasos.map((p) => (
                  <li key={p.orden} className="flex items-start gap-3 text-small">
                    <span className="flex items-center justify-center w-6 h-6 rounded-badge bg-brand-100 text-brand-700 font-heading text-caption shrink-0 mt-0.5">
                      {p.orden}
                    </span>
                    <span className="text-txt-main">{p.instruccion}</span>
                  </li>
                ))}
              </ol>
            )}
          </Card>
        </div>

        {/* Columna derecha: Panel de escalado y ejecución */}
        <div className="lg:col-span-5">
          <Card tone="tint" className="space-y-4">
            <CardHeader
              title="Escalador de tanda"
              icon={<Scale />}
              iconTone="tint"
            />

            <form onSubmit={handleScale} className="space-y-3">
              <SegmentedControl<"target_yield" | "factor">
                aria-label="Modo de escalado"
                value={mode}
                onChange={(m) => {
                  setMode(m);
                  setValue(m === "target_yield" ? recipe.rendimiento_base : 1);
                }}
                options={[
                  {
                    value: "target_yield",
                    label: `Por rendimiento (${recipe.unidad_rendimiento})`,
                  },
                  { value: "factor", label: "Por factor (x)" },
                ]}
              />

              <div className="flex gap-2">
                <NumberInput
                  required
                  value={value}
                  onValueChange={setValue}
                  placeholder={
                    mode === "target_yield"
                      ? String(recipe.rendimiento_base)
                      : "1"
                  }
                  aria-label={
                    mode === "target_yield" ? "Rendimiento objetivo" : "Factor"
                  }
                />
                <Button type="submit" loading={scaling}>
                  Calcular
                </Button>
              </div>
            </form>

            {scaled && (
              <div className="pt-3.5 border-t border-brand-200 space-y-4">
                <div className="flex items-center justify-between gap-2 rounded-control bg-surface border border-brand-light px-3.5 py-2.5 text-small">
                  <span>
                    Factor:{" "}
                    <Badge variant="brand" className="font-mono ml-1">
                      x{scaled.factor}
                    </Badge>
                  </span>
                  <span>
                    Esperado:{" "}
                    <strong className="font-mono text-brand-700">
                      {scaled.rendimiento_esperado} {scaled.unidad_rendimiento}
                    </strong>
                  </span>
                </div>

                {stockCheck && scaled.ingredientes_consolidados.length > 0 && (
                  <div className="space-y-2.5">
                    {stockCheck.canMake ? (
                      <Alert kind="success">
                        ¡Te alcanza el stock! Tienes todos los insumos en tu
                        despensa para esta tanda
                        {subRecipesTotalCount > 0
                          ? ` (incluyendo ${subRecipesTotalCount} sub-receta${subRecipesTotalCount === 1 ? "" : "s"}).`
                          : "."}
                      </Alert>
                    ) : stockCheck.hasShortage ? (
                      <div className="rounded-control border border-warning-border bg-warning-bg/70 p-3.5 space-y-2.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="inline-flex items-center gap-1.5 text-small font-semibold text-warning">
                            <ShoppingCart className="w-4 h-4 shrink-0" aria-hidden />
                            Te faltan {stockCheck.missingCount} insumo
                            {stockCheck.missingCount === 1 ? "" : "s"}
                            {subRecipesTotalCount > 0 && " (con sub-recetas)"}
                          </span>
                          <Link
                            to="/pantry"
                            className="inline-flex items-center gap-1 text-caption font-medium text-brand-700 hover:underline"
                          >
                            <Package className="w-3.5 h-3.5" aria-hidden />
                            Mi Despensa
                          </Link>
                        </div>
                        <ul className="space-y-1 text-caption text-txt-main">
                          {stockCheck.shoppingList.map((miss) => (
                            <li
                              key={miss.ingrediente_id}
                              className="flex items-center justify-between gap-2"
                            >
                              <span className="truncate">{miss.nombre}</span>
                              <span className="font-mono text-warning shrink-0">
                                Comprar {miss.missing} {miss.unidad}
                                {miss.available > 0 &&
                                  ` (tienes ${miss.available})`}
                              </span>
                            </li>
                          ))}
                        </ul>
                      </div>
                    ) : (
                      <Alert kind="info">
                        Hay {stockCheck.unknownCount} insumo
                        {stockCheck.unknownCount === 1 ? "" : "s"} con unidad
                        distinta en tu despensa; verifica manualmente si alcanza.
                      </Alert>
                    )}
                  </div>
                )}

                <div>
                  <div className="flex items-center justify-between gap-2 mb-1.5">
                    <h3 className="text-caption uppercase tracking-wide text-txt-muted">
                      Mise en place (Consolidado total)
                    </h3>
                    {subRecipesTotalCount > 0 && (
                      <Badge variant="sky" size="sm">
                        Directos + {subRecipesTotalCount} sub-receta
                        {subRecipesTotalCount === 1 ? "" : "s"}
                      </Badge>
                    )}
                  </div>
                  <div className="rounded-control bg-surface border border-brand-light px-3.5 py-1">
                    <ul>
                      {scaled.ingredientes_consolidados.map((item) => {
                        const st = stockCheck?.byIngredientId.get(
                          item.ingrediente_id,
                        );
                        return (
                          <KeyValueRow
                            key={item.ingrediente_id}
                            label={
                              <span className="inline-flex flex-wrap items-center gap-1.5">
                                <span>
                                  {ingredientMap.get(item.ingrediente_id) ??
                                    `Ingrediente #${item.ingrediente_id}`}
                                </span>
                                {st?.status === "ok" && (
                                  <Badge variant="success" size="sm">
                                    Alcanza
                                  </Badge>
                                )}
                                {st?.status === "short" && (
                                  <Badge variant="warning" size="sm">
                                    Faltan {st.missing} {st.unidad}
                                  </Badge>
                                )}
                                {st?.status === "missing" && (
                                  <Badge variant="danger" size="sm">
                                    Sin stock
                                  </Badge>
                                )}
                                {st?.status === "unknown" && st.pantryNote && (
                                  <Badge variant="info" size="sm">
                                    {st.pantryNote}
                                  </Badge>
                                )}
                              </span>
                            }
                            value={`${item.cantidad_total} ${item.unidad}`}
                          />
                        );
                      })}
                    </ul>
                  </div>
                </div>

                {Boolean(scaled.desglose.sub_recetas?.length) && (
                  <div>
                    <h3 className="text-caption uppercase tracking-wide text-txt-muted mb-1.5">
                      Desglose de sub-recetas
                    </h3>
                    <SubRecipeBreakdownList
                      subs={scaled.desglose.sub_recetas!}
                      ingredientMap={ingredientMap}
                    />
                  </div>
                )}

                <div className="pt-3 border-t border-brand-200 space-y-2.5">
                  <Input
                    type="text"
                    value={execNotes}
                    onChange={(e) => setExecNotes(e.target.value)}
                    placeholder="Notas opcionales para esta producción..."
                  />
                  <Button
                    variant="success"
                    fullWidth
                    loading={starting}
                    icon={<Play className="w-4 h-4" />}
                    onClick={handleStartExecution}
                  >
                    Iniciar Producción (Guardar Snapshot)
                  </Button>
                </div>
              </div>
            )}
          </Card>
        </div>
      </div>
    </div>
  );
}
