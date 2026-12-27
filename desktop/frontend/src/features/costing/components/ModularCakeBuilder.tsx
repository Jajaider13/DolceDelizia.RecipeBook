import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  AlertTriangle,
  BookmarkPlus,
  Check,
  ClipboardList,
  Copy,
  Layers,
  Plus,
  Ruler,
  Sparkles,
  Trash2,
  Wheat,
} from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  EmptyState,
  Field,
  IconButton,
  Input,
  NumberInput,
  PanConverterPanel,
  Select,
  Skeleton,
  Textarea,
} from "../../../components";
import { formatCOP } from "../../../lib/currency";
import { recipesApi } from "../../recipes/api";
import type { Recipe } from "../../recipes/types";
import { costingApi } from "../api";
import {
  buildModularOrderPrefill,
  buildModularWhatsAppText,
  buildSaveAsRecipePayload,
} from "../modularBuilderUtils";
import type {
  CostConfig,
  ExtraCostItem,
  ModularCostResult,
} from "../types";
import { CostBreakdownVisual } from "./CostBreakdownVisual";
import { FreeExtrasEditor } from "./FreeExtrasEditor";
import { MarginControls, type MarginDraft } from "./MarginControls";

interface LayerRow {
  uid: string;
  rol: string;
  receta_id: number;
  factor: number | undefined;
}

interface ModularCakeBuilderProps {
  recipes: Recipe[];
  config: CostConfig;
  onRecipeCreated?: () => Promise<void> | void;
}

const SUGGESTED_ROLES = ["Bizcocho", "Relleno", "Cobertura"];

function makeUid(): string {
  return `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
}

export function ModularCakeBuilder({
  recipes,
  config,
  onRecipeCreated,
}: ModularCakeBuilderProps) {
  const navigate = useNavigate();

  const [cakeName, setCakeName] = useState("Torta personalizada");
  const [targetYield, setTargetYield] = useState<number | undefined>(15);
  const [yieldUnit, setYieldUnit] = useState("porciones");
  const [assemblyMin, setAssemblyMin] = useState<number | undefined>(30);

  const [layers, setLayers] = useState<LayerRow[]>(() =>
    SUGGESTED_ROLES.map((rol, idx) => ({
      uid: `init-${idx}`,
      rol,
      receta_id: recipes[idx]?.id ?? recipes[0]?.id ?? 0,
      factor: 1,
    })),
  );

  // When recipes load asynchronously and layers had 0, prefill them cleanly
  useEffect(() => {
    if (recipes.length === 0) return;
    setLayers((prev) => {
      if (prev.every((l) => l.receta_id > 0)) return prev;
      return prev.map((l, idx) =>
        l.receta_id > 0
          ? l
          : { ...l, receta_id: recipes[idx]?.id ?? recipes[0]?.id ?? 0 },
      );
    });
  }, [recipes]);

  const [usePanScale, setUsePanScale] = useState(false);
  const [globalFactor, setGlobalFactor] = useState<number>(1);
  const [panSummary, setPanSummary] = useState("");
  const [extras, setExtras] = useState<ExtraCostItem[]>([]);

  const [marginDraft, setMarginDraft] = useState<MarginDraft>({
    margen_ganancia_pct: config.margen_ganancia_pct,
    crecimiento_pct: config.crecimiento_pct,
    servicios_pct: config.servicios_pct,
    comision_pct: config.comision_pct,
    precio_venta_simulado: undefined,
  });

  const [result, setResult] = useState<ModularCostResult | null>(null);
  const [calculating, setCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Save as recipe state
  const [savingRecipe, setSavingRecipe] = useState(false);
  const [savedRecipe, setSavedRecipe] = useState<{ id: number; nombre: string } | null>(
    null,
  );

  // WhatsApp state
  const [waAnticipoPct, setWaAnticipoPct] = useState<number | undefined>(50);
  const [waText, setWaText] = useState("");
  const [waEdited, setWaEdited] = useState(false);
  const [copiedWa, setCopiedWa] = useState(false);

  const activeLayers = useMemo(
    () =>
      layers.filter(
        (l) => l.receta_id > 0 && (l.factor ?? 0) > 0,
      ),
    [layers],
  );

  // Live modular calculation
  useEffect(() => {
    if (activeLayers.length === 0) {
      setResult(null);
      return;
    }
    const sumPct =
      (marginDraft.margen_ganancia_pct || 0) +
      (marginDraft.crecimiento_pct || 0) +
      (marginDraft.comision_pct || 0);
    if (sumPct >= 95) return;

    const timer = window.setTimeout(async () => {
      setCalculating(true);
      setError(null);
      try {
        const res = await costingApi.calculateModular({
          nombre: cakeName.trim() || "Torta personalizada",
          rendimiento_objetivo: targetYield && targetYield > 0 ? targetYield : 1,
          unidad_rendimiento: yieldUnit.trim() || "porciones",
          factor_global: usePanScale ? globalFactor : 1,
          componentes: activeLayers.map((l) => ({
            rol: l.rol.trim() || "Capa",
            receta_id: l.receta_id,
            factor: l.factor ?? 1,
          })),
          tiempo_armado_extra_min: assemblyMin ?? 0,
          extras_puntuales: extras.filter(
            (e) => e.nombre.trim() !== "" || e.monto > 0,
          ),
          margen_ganancia_pct: marginDraft.margen_ganancia_pct,
          crecimiento_pct: marginDraft.crecimiento_pct,
          servicios_pct: marginDraft.servicios_pct,
          comision_pct: marginDraft.comision_pct,
          precio_venta_simulado:
            marginDraft.precio_venta_simulado &&
            marginDraft.precio_venta_simulado > 0
              ? marginDraft.precio_venta_simulado
              : undefined,
        });
        setResult(res);
      } catch (err) {
        setError(
          err instanceof Error
            ? err.message
            : "Error calculando torta modular",
        );
      } finally {
        setCalculating(false);
      }
    }, 200);

    return () => window.clearTimeout(timer);
  }, [
    cakeName,
    targetYield,
    yieldUnit,
    assemblyMin,
    activeLayers,
    usePanScale,
    globalFactor,
    extras,
    marginDraft,
  ]);

  const generatedWa = useMemo(() => {
    if (!result) return "";
    return buildModularWhatsAppText(
      cakeName,
      result,
      usePanScale ? panSummary : "",
      waAnticipoPct,
    );
  }, [cakeName, result, usePanScale, panSummary, waAnticipoPct]);

  useEffect(() => {
    if (!waEdited) setWaText(generatedWa);
  }, [generatedWa, waEdited]);

  const addLayer = () => {
    setLayers((prev) => [
      ...prev,
      {
        uid: makeUid(),
        rol: "Capa adicional",
        receta_id: recipes[0]?.id ?? 0,
        factor: 1,
      },
    ]);
  };

  const updateLayer = (uid: string, patch: Partial<LayerRow>) => {
    setLayers((prev) =>
      prev.map((row) => (row.uid === uid ? { ...row, ...patch } : row)),
    );
  };

  const removeLayer = (uid: string) => {
    setLayers((prev) => prev.filter((row) => row.uid !== uid));
  };

  const handleSaveAsRecipe = async () => {
    if (!result) return;
    setSavingRecipe(true);
    setError(null);
    setSavedRecipe(null);
    try {
      const payload = buildSaveAsRecipePayload(
        cakeName,
        targetYield && targetYield > 0 ? targetYield : result.rendimiento_esperado,
        yieldUnit,
        result,
        extras,
        assemblyMin ?? 0,
      );
      const created = await recipesApi.create(payload);
      setSavedRecipe({ id: created.id, nombre: created.nombre });
      await onRecipeCreated?.();
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "No se pudo guardar como receta",
      );
    } finally {
      setSavingRecipe(false);
    }
  };

  const handleCreateOrder = () => {
    if (!result) return;
    const prefillOrder = buildModularOrderPrefill(cakeName, result, extras);
    navigate("/orders", { state: { prefillOrder } });
  };

  const handleCopyWhatsApp = async () => {
    try {
      await navigator.clipboard.writeText(waText);
      setCopiedWa(true);
      window.setTimeout(() => setCopiedWa(false), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  if (recipes.length === 0) {
    return (
      <EmptyState
        icon={<Layers />}
        title="Crea tus recetas base primero"
        description="Para armar una torta modular necesitas al menos una receta (ej. bizcocho, relleno o cobertura) en Mis Recetas."
        action={
          <Link to="/recipes/new">
            <Button>Crear primera receta</Button>
          </Link>
        }
      />
    );
  }

  return (
    <div className="space-y-5">
      {error && <Alert kind="danger">{error}</Alert>}

      {savedRecipe && (
        <Alert kind="success">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span>
              <strong>¡Guardada en Mis Recetas!</strong>{" "}
              {savedRecipe.nombre} ya quedó lista con todas sus capas como sub-recetas.
            </span>
            <Link to={`/recipes/${savedRecipe.id}`}>
              <Button size="sm" variant="secondary">
                Ver receta
              </Button>
            </Link>
          </div>
        </Alert>
      )}

      <div className="grid grid-cols-1 xl:grid-cols-12 gap-6 items-start">
        {/* Columna izquierda: configuración de capas, molde, extras y márgenes */}
        <div className="xl:col-span-5 space-y-5">
          <Card className="space-y-4">
            <CardHeader
              title="Datos de la torta"
              icon={<Layers />}
              iconTone="default"
            />

            <Field label="Nombre de la torta" htmlFor="mod-name">
              <Input
                id="mod-name"
                value={cakeName}
                onChange={(e) => {
                  setCakeName(e.target.value);
                  setWaEdited(false);
                }}
                placeholder="Ej. Torta Red Velvet 20 porciones"
              />
            </Field>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <Field label="Rendimiento" htmlFor="mod-yield">
                <NumberInput
                  id="mod-yield"
                  value={targetYield}
                  onValueChange={(v) => {
                    setTargetYield(v);
                    setWaEdited(false);
                  }}
                  placeholder="15"
                />
              </Field>
              <Field label="Unidad" htmlFor="mod-unit">
                <Input
                  id="mod-unit"
                  value={yieldUnit}
                  onChange={(e) => {
                    setYieldUnit(e.target.value);
                    setWaEdited(false);
                  }}
                  placeholder="porciones"
                />
              </Field>
              <Field
                label="Armado extra (min)"
                htmlFor="mod-assembly"
                hint="Decoración / montaje"
              >
                <NumberInput
                  id="mod-assembly"
                  value={assemblyMin}
                  onValueChange={setAssemblyMin}
                  placeholder="30"
                />
              </Field>
            </div>
          </Card>

          <Card className="space-y-4">
            <CardHeader
              title="Capas y componentes"
              icon={<Layers />}
              iconTone="mint"
              action={
                <Button
                  size="sm"
                  variant="secondary"
                  icon={<Plus className="w-4 h-4" />}
                  onClick={addLayer}
                >
                  Agregar capa
                </Button>
              }
            />

            <div className="space-y-3">
              {layers.map((layer, index) => (
                <div
                  key={layer.uid}
                  className="p-3 rounded-control bg-surface-subtle border border-border space-y-2.5"
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex-1">
                      <Input
                        aria-label={`Rol de capa ${index + 1}`}
                        value={layer.rol}
                        onChange={(e) => {
                          updateLayer(layer.uid, { rol: e.target.value });
                          setWaEdited(false);
                        }}
                        placeholder="Ej. Bizcocho, Relleno, Ganache..."
                      />
                    </div>
                    {layers.length > 1 && (
                      <IconButton
                        aria-label={`Eliminar capa ${layer.rol || index + 1}`}
                        variant="ghost"
                        onClick={() => removeLayer(layer.uid)}
                      >
                        <Trash2 className="w-4 h-4 text-danger" />
                      </IconButton>
                    )}
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-end">
                    <div className="sm:col-span-8">
                      <Field label="Receta">
                        <Select
                          aria-label={`Receta para ${layer.rol || `capa ${index + 1}`}`}
                          value={layer.receta_id}
                          onChange={(e) => {
                            updateLayer(layer.uid, {
                              receta_id: Number(e.target.value),
                            });
                            setWaEdited(false);
                          }}
                        >
                          {recipes.map((r) => (
                            <option key={r.id} value={r.id}>
                              {r.nombre} ({r.rendimiento_base}{" "}
                              {r.unidad_rendimiento})
                            </option>
                          ))}
                        </Select>
                      </Field>
                    </div>
                    <div className="sm:col-span-4">
                      <Field label="Lotes (×)">
                        <NumberInput
                          aria-label={`Factor para ${layer.rol || `capa ${index + 1}`}`}
                          value={layer.factor}
                          onValueChange={(v) =>
                            updateLayer(layer.uid, { factor: v })
                          }
                          placeholder="1"
                        />
                      </Field>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </Card>

          <Card className="space-y-3">
            <CardHeader
              title="Escalado global por molde (opcional)"
              icon={<Ruler />}
              iconTone="sky"
              action={
                <label className="inline-flex items-center gap-2 text-small text-txt-main cursor-pointer">
                  <input
                    type="checkbox"
                    checked={usePanScale}
                    onChange={(e) => {
                      setUsePanScale(e.target.checked);
                      if (!e.target.checked) {
                        setGlobalFactor(1);
                        setPanSummary("");
                      }
                      setWaEdited(false);
                    }}
                    className="accent-brand-600"
                  />
                  <span>Activar</span>
                </label>
              }
            />
            {usePanScale ? (
              <PanConverterPanel
                baseYield={targetYield}
                yieldUnit={yieldUnit}
                onFactorChange={(f, summary) => {
                  setGlobalFactor(f);
                  setPanSummary(summary);
                  setWaEdited(false);
                }}
              />
            ) : (
              <p className="text-caption text-txt-muted">
                Actívalo si deseas escalar todas las capas proporcionalmente a otro tamaño de molde redondo o multipiso.
              </p>
            )}
          </Card>

          <Card>
            <CardHeader
              title="Extras de decoración, empaque o domicilio"
              icon={<Sparkles />}
              iconTone="berry"
            />
            <FreeExtrasEditor
              items={extras}
              onChange={setExtras}
              emptyText="Agrega caja alta, base dorada, topper, flores naturales o domicilio."
              addLabel="Agregar extra"
            />
          </Card>

          <MarginControls
            value={marginDraft}
            onChange={setMarginDraft}
            onReset={() =>
              setMarginDraft({
                margen_ganancia_pct: config.margen_ganancia_pct,
                crecimiento_pct: config.crecimiento_pct,
                servicios_pct: config.servicios_pct,
                comision_pct: config.comision_pct,
                precio_venta_simulado: undefined,
              })
            }
            showServicesPct={
              (config.modo_servicios ?? "porcentaje") === "porcentaje"
            }
          />
        </div>

        {/* Columna derecha: resumen por capa, desglose visual, mise en place y acciones */}
        <div className="xl:col-span-7 space-y-5">
          {calculating && !result ? (
            <Skeleton className="h-96 rounded-card" />
          ) : result ? (
            <>
              <Card className="space-y-3">
                <CardHeader
                  title="Resumen por capa"
                  icon={<Layers />}
                  iconTone="default"
                  action={
                    <Badge variant="brand">
                      {result.componentes.length}{" "}
                      {result.componentes.length === 1 ? "capa" : "capas"}
                    </Badge>
                  }
                />
                <div className="divide-y divide-border">
                  {result.componentes.map((comp, idx) => (
                    <div
                      key={`${comp.receta_id}-${comp.rol}-${idx}`}
                      className="py-2.5 flex flex-wrap items-center justify-between gap-2 text-small"
                    >
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge size="sm" variant="subtle">
                          {comp.rol || "Capa"}
                        </Badge>
                        <span className="font-medium text-txt-main">
                          {comp.nombre}
                        </span>
                        <span className="text-caption text-txt-muted">
                          ×{Number(comp.factor_aplicado.toFixed(2))} (
                          {Number(comp.rendimiento_esperado.toFixed(2))}{" "}
                          {comp.unidad_rendimiento})
                        </span>
                      </div>
                      <div className="font-mono tabular-nums text-txt-main font-medium">
                        {formatCOP(comp.costo_materia_prima_cop)}
                      </div>
                    </div>
                  ))}
                </div>
              </Card>

              <CostBreakdownVisual result={result} />

              <Card className="space-y-3">
                <CardHeader
                  title="Mise en place consolidado"
                  icon={<Wheat />}
                  iconTone="mint"
                  action={
                    result.ingredientes_sin_precio &&
                    result.ingredientes_sin_precio.length > 0 ? (
                      <Badge variant="warning">
                        <AlertTriangle className="w-3.5 h-3.5 mr-1 inline" />
                        {result.ingredientes_sin_precio.length} sin precio
                      </Badge>
                    ) : (
                      <Badge variant="mint">
                        {result.ingredientes?.length ?? 0} ingredientes
                      </Badge>
                    )
                  }
                />
                {!result.ingredientes || result.ingredientes.length === 0 ? (
                  <p className="text-small text-txt-muted">
                    Las recetas seleccionadas no tienen ingredientes registrados aún.
                  </p>
                ) : (
                  <div className="divide-y divide-border max-h-72 overflow-y-auto pr-1">
                    {result.ingredientes.map((ing) => (
                      <div
                        key={`${ing.ingrediente_id}-${ing.unidad}`}
                        className="py-2 flex items-center justify-between gap-3 text-small"
                      >
                        <div className="flex items-center gap-2 min-w-0">
                          <span className="text-txt-main truncate">
                            {ing.nombre}
                          </span>
                          {!ing.tiene_precio && (
                            <Badge size="sm" variant="warning">
                              Sin precio
                            </Badge>
                          )}
                          {ing.es_estimado && (
                            <Badge size="sm" variant="accent">
                              Estimado
                            </Badge>
                          )}
                        </div>
                        <div className="flex items-center gap-4 shrink-0 font-mono tabular-nums">
                          <span className="text-txt-muted">
                            {Number(ing.cantidad.toFixed(2))} {ing.unidad}
                          </span>
                          <span className="font-medium text-txt-main w-24 text-right">
                            {ing.tiene_precio ? formatCOP(ing.subtotal_cop) : "—"}
                          </span>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </Card>

              <Card className="space-y-4">
                <CardHeader
                  title="Acciones y cotización WhatsApp"
                  icon={<Copy />}
                  iconTone="default"
                  action={
                    <div className="flex flex-wrap items-center gap-2">
                      <Button
                        size="sm"
                        variant="secondary"
                        icon={<BookmarkPlus className="w-4 h-4" />}
                        onClick={handleSaveAsRecipe}
                        disabled={savingRecipe}
                      >
                        {savingRecipe ? "Guardando..." : "Guardar como receta"}
                      </Button>
                      <Button
                        size="sm"
                        variant="secondary"
                        icon={<ClipboardList className="w-4 h-4" />}
                        onClick={handleCreateOrder}
                      >
                        Crear pedido
                      </Button>
                      <Button
                        size="sm"
                        variant={copiedWa ? "mint" : "primary"}
                        icon={
                          copiedWa ? (
                            <Check className="w-4 h-4" />
                          ) : (
                            <Copy className="w-4 h-4" />
                          )
                        }
                        onClick={handleCopyWhatsApp}
                      >
                        {copiedWa ? "¡Copiado!" : "Copiar para WhatsApp"}
                      </Button>
                    </div>
                  }
                />

                <div className="flex items-center gap-2 text-small">
                  <span className="text-caption text-txt-muted">
                    Anticipo (%):
                  </span>
                  <div className="w-24">
                    <NumberInput
                      aria-label="Porcentaje de anticipo"
                      value={waAnticipoPct}
                      onValueChange={(v) => {
                        setWaAnticipoPct(v);
                        setWaEdited(false);
                      }}
                      placeholder="50"
                    />
                  </div>
                </div>

                <Textarea
                  aria-label="Texto de cotización modular para WhatsApp"
                  value={waText}
                  onChange={(e) => {
                    setWaText(e.target.value);
                    setWaEdited(true);
                  }}
                  rows={8}
                  className="font-body text-small"
                />
              </Card>
            </>
          ) : (
            <EmptyState
              icon={<Layers />}
              title="Selecciona al menos una capa"
              description="Elige las recetas de tu torta en la columna izquierda para ver el costo en COP y el mise en place consolidado."
            />
          )}
        </div>
      </div>
    </div>
  );
}
