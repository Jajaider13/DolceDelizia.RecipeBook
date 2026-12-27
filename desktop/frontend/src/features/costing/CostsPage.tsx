import { useCallback, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import {
  AlertTriangle,
  Calculator,
  Check,
  CheckCircle2,
  ClipboardList,
  Clock,
  Copy,
  Flame,
  Layers,
  Percent,
  Save,
  Settings2,
  Sparkles,
  TrendingUp,
  Wheat,
} from "lucide-react";
import { costingApi } from "./api";
import type {
  CostConfig,
  CostResult,
  ExtraCostItem,
  OverviewResponse,
  ServiceMode,
} from "./types";
import {
  CostBreakdownVisual,
  marginStatusMeta,
} from "./components/CostBreakdownVisual";
import {
  MarginControls,
  type MarginDraft,
} from "./components/MarginControls";
import { FreeExtrasEditor } from "./components/FreeExtrasEditor";
import { ModularCakeBuilder } from "./components/ModularCakeBuilder";
import { recipesApi } from "../recipes/api";
import type { Recipe } from "../recipes/types";
import { formatCOP, formatPct } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  DataTable,
  EmptyState,
  Field,
  NumberInput,
  PageHeader,
  PanConverterPanel,
  SearchBar,
  SegmentedControl,
  Select,
  Skeleton,
  StatCard,
  Td,
  Textarea,
  Tr,
} from "../../components";

type CostTab = "overview" | "quoter" | "builder" | "config";
type OverviewFilter = "all" | "alerts" | "incomplete" | "healthy";

export function CostsPage() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const initialTab = (searchParams.get("tab") as CostTab) || "overview";
  const initialRecipeId = Number(searchParams.get("recipeId") || 0);

  const [tab, setTab] = useState<CostTab>(
    ["overview", "quoter", "builder", "config"].includes(initialTab)
      ? initialTab
      : "overview",
  );

  // Overview state
  const [overview, setOverview] = useState<OverviewResponse | null>(null);
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState<OverviewFilter>("all");

  // Config state
  const [configDraft, setConfigDraft] = useState<CostConfig | null>(null);
  const [savingConfig, setSavingConfig] = useState(false);
  const [configSavedMsg, setConfigSavedMsg] = useState<string | null>(null);

  // Quoter state
  const [selectedRecipeId, setSelectedRecipeId] = useState<number>(initialRecipeId);
  const [selectedRecipe, setSelectedRecipe] = useState<Recipe | null>(null);
  const [scaleMode, setScaleMode] = useState<"target_yield" | "factor" | "pan">("factor");
  const [scaleValue, setScaleValue] = useState<number | undefined>(1);
  const [panSummary, setPanSummary] = useState("");
  const [extrasPuntuales, setExtrasPuntuales] = useState<ExtraCostItem[]>([]);
  const [quickEstimatedMP, setQuickEstimatedMP] = useState<number | undefined>(undefined);
  const [marginDraft, setMarginDraft] = useState<MarginDraft>({
    margen_ganancia_pct: 0,
    crecimiento_pct: 0,
    servicios_pct: 0,
    comision_pct: 0,
    precio_venta_simulado: undefined,
  });
  const [marginDirty, setMarginDirty] = useState(false);
  const [quoteResult, setQuoteResult] = useState<CostResult | null>(null);
  const [calculating, setCalculating] = useState(false);
  const [savingRecipePricing, setSavingRecipePricing] = useState(false);
  const [quoteFeedback, setQuoteFeedback] = useState<string | null>(null);

  // WhatsApp summary state
  const [waIncludeExtras, setWaIncludeExtras] = useState(true);
  const [waAnticipoPct, setWaAnticipoPct] = useState<number | undefined>(50);
  const [waCustomText, setWaCustomText] = useState("");
  const [waEditedManually, setWaEditedManually] = useState(false);
  const [copiedWa, setCopiedWa] = useState(false);

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [ov, recs] = await Promise.all([
        costingApi.getOverview(),
        recipesApi.list(),
      ]);
      setOverview(ov);
      setConfigDraft(ov.config);
      setRecipes(recs);
      setSelectedRecipeId((prev) => {
        if (prev > 0 && recs.some((r) => r.id === prev)) return prev;
        return recs[0]?.id ?? 0;
      });
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error cargando costos");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  const handleTabChange = (next: CostTab) => {
    setTab(next);
    const params = new URLSearchParams(searchParams);
    params.set("tab", next);
    setSearchParams(params, { replace: true });
  };

  const openInQuoter = (recipeId: number) => {
    setSelectedRecipeId(recipeId);
    setTab("quoter");
    setSearchParams({ tab: "quoter", recipeId: String(recipeId) }, { replace: true });
  };

  // Load selected recipe details when recipe changes in quoter
  useEffect(() => {
    if (!selectedRecipeId || !overview) {
      setSelectedRecipe(null);
      return;
    }
    let cancelled = false;
    recipesApi
      .getById(selectedRecipeId)
      .then((rec) => {
        if (cancelled) return;
        setSelectedRecipe(rec);
        setScaleMode("target_yield");
        setScaleValue(rec.rendimiento_base);
        setQuickEstimatedMP(undefined);
        setExtrasPuntuales([]);
        setMarginDraft({
          margen_ganancia_pct:
            rec.margen_ganancia_pct ?? overview.config.margen_ganancia_pct,
          crecimiento_pct:
            rec.crecimiento_pct ?? overview.config.crecimiento_pct,
          servicios_pct: rec.servicios_pct ?? overview.config.servicios_pct,
          comision_pct: rec.comision_pct ?? overview.config.comision_pct,
          precio_venta_simulado: rec.precio_venta_fijado,
        });
        setMarginDirty(false);
        setWaEditedManually(false);
      })
      .catch(() => {
        if (!cancelled) setSelectedRecipe(null);
      });
    return () => {
      cancelled = true;
    };
  }, [selectedRecipeId, overview]);

  // Run live calculation in quoter
  useEffect(() => {
    if (tab !== "quoter" || !selectedRecipeId || !scaleValue || scaleValue <= 0) {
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
        const res = await costingApi.calculateRecipe(selectedRecipeId, {
          ...(scaleMode === "target_yield"
            ? { target_yield: scaleValue }
            : { factor: scaleValue }),
          margen_ganancia_pct: marginDraft.margen_ganancia_pct,
          crecimiento_pct: marginDraft.crecimiento_pct,
          servicios_pct: marginDraft.servicios_pct,
          comision_pct: marginDraft.comision_pct,
          precio_venta_simulado:
            marginDraft.precio_venta_simulado && marginDraft.precio_venta_simulado > 0
              ? marginDraft.precio_venta_simulado
              : undefined,
          costo_estimado_receta_override:
            quickEstimatedMP && quickEstimatedMP > 0 ? quickEstimatedMP : undefined,
          extras_puntuales: extrasPuntuales.filter(
            (e) => e.nombre.trim() !== "" || e.monto > 0,
          ),
        });
        setQuoteResult(res);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Error calculando costos");
      } finally {
        setCalculating(false);
      }
    }, 180);

    return () => window.clearTimeout(timer);
  }, [
    tab,
    selectedRecipeId,
    scaleMode,
    scaleValue,
    marginDraft,
    extrasPuntuales,
    quickEstimatedMP,
  ]);

  // Build WhatsApp message automatically unless manually edited
  const generatedWaText = useMemo(() => {
    if (!quoteResult) return "";
    const finalPrice =
      quoteResult.precio_fijado_eval?.precio_fijado ?? quoteResult.precio_sugerido;
    const lines: string[] = [
      `Hola! Te comparto la cotización de *Dolce Delizia*:`,
      ``,
      `*Producto:* ${quoteResult.nombre}`,
      `*Cantidad:* ${quoteResult.rendimiento_esperado} ${quoteResult.unidad_rendimiento}${scaleMode === "pan" && panSummary ? ` (${panSummary})` : ""}`,
    ];
    if (waIncludeExtras && quoteResult.extras && quoteResult.extras.length > 0) {
      const names = quoteResult.extras
        .filter((e) => e.nombre.trim() !== "")
        .map((e) => e.nombre.trim());
      if (names.length > 0) {
        lines.push(`*Incluye:* ${names.join(", ")}`);
      }
    }
    lines.push(`*Valor total:* ${formatCOP(finalPrice)} COP`);
    if (waAnticipoPct && waAnticipoPct > 0 && waAnticipoPct < 100) {
      const anticipo = Math.round((finalPrice * waAnticipoPct) / 100);
      lines.push(
        `*Reserva (${waAnticipoPct}%):* ${formatCOP(anticipo)} COP para confirmar tu pedido`,
      );
    }
    lines.push(``, `Quedo atenta para confirmar fecha y detalles.`);
    return lines.join("\n");
  }, [quoteResult, waIncludeExtras, waAnticipoPct]);

  useEffect(() => {
    if (!waEditedManually) {
      setWaCustomText(generatedWaText);
    }
  }, [generatedWaText, waEditedManually]);

  const handleCopyWhatsApp = async () => {
    try {
      await navigator.clipboard.writeText(waCustomText);
      setCopiedWa(true);
      window.setTimeout(() => setCopiedWa(false), 2200);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  const handleCreateOrderFromQuote = () => {
    if (!quoteResult) return;
    const finalPrice =
      quoteResult.precio_fijado_eval?.precio_fijado ?? quoteResult.precio_sugerido;
    const puntualExtras = extrasPuntuales.filter(
      (e) => e.nombre.trim() !== "" || e.monto > 0,
    );
    const puntualTotal = puntualExtras.reduce(
      (acc, e) => acc + (e.es_escalable ? e.monto * quoteResult.factor : e.monto),
      0,
    );
    const mainPrice = Math.max(0, Math.round(finalPrice - puntualTotal));
    const mainCost = Math.max(
      0,
      Math.round(quoteResult.costo_operativo_total - puntualTotal),
    );

    const items = [
      {
        tipo: "receta" as const,
        receta_id: quoteResult.receta_id,
        nombre: quoteResult.nombre,
        factor: quoteResult.factor,
        cantidad: quoteResult.rendimiento_esperado,
        unidad: quoteResult.unidad_rendimiento,
        costo_operativo_cop: mainCost,
        precio_unitario_cop:
          quoteResult.rendimiento_esperado > 0
            ? Math.round(mainPrice / quoteResult.rendimiento_esperado)
            : mainPrice,
        subtotal_cop: mainPrice,
      },
      ...puntualExtras.map((e) => {
        const applied = Math.round(
          e.es_escalable ? e.monto * quoteResult.factor : e.monto,
        );
        return {
          tipo: "libre" as const,
          nombre: e.nombre.trim() || "Extra",
          factor: 1,
          cantidad: 1,
          unidad: "ud",
          costo_operativo_cop: applied,
          precio_unitario_cop: applied,
          subtotal_cop: applied,
          notas: e.notas ?? "",
        };
      }),
    ];

    navigate("/orders", {
      state: {
        prefillOrder: {
          items,
          notas: `Cotizado desde Costos (${formatCOP(finalPrice)} COP)`,
        },
      },
    });
  };

  const handleSaveMarginsToRecipe = async () => {
    if (!selectedRecipe) return;
    setSavingRecipePricing(true);
    setQuoteFeedback(null);
    try {
      await recipesApi.patch(selectedRecipe.id, {
        margen_ganancia_pct: marginDraft.margen_ganancia_pct,
        crecimiento_pct: marginDraft.crecimiento_pct,
        servicios_pct: marginDraft.servicios_pct,
        comision_pct: marginDraft.comision_pct,
      });
      setQuoteFeedback("Márgenes guardados en la receta.");
      setMarginDirty(false);
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error guardando márgenes");
    } finally {
      setSavingRecipePricing(false);
    }
  };

  const handleSaveFixedPriceToRecipe = async () => {
    if (!selectedRecipe || !marginDraft.precio_venta_simulado) return;
    setSavingRecipePricing(true);
    setQuoteFeedback(null);
    try {
      const baseFactor = quoteResult?.factor || 1;
      const basePrice = Math.round(
        marginDraft.precio_venta_simulado / baseFactor,
      );
      await recipesApi.patch(selectedRecipe.id, {
        precio_venta_fijado: basePrice,
      });
      setQuoteFeedback(
        `Precio fijado guardado (${formatCOP(basePrice)} para el rendimiento base).`,
      );
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error fijando precio");
    } finally {
      setSavingRecipePricing(false);
    }
  };

  const handleSaveConfig = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!configDraft) return;
    setSavingConfig(true);
    setError(null);
    setConfigSavedMsg(null);
    try {
      const saved = await costingApi.saveConfig(configDraft);
      setConfigDraft(saved);
      setConfigSavedMsg("Configuración de costos guardada en COP.");
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error guardando configuración");
    } finally {
      setSavingConfig(false);
    }
  };

  // Live preview of config with $ 50.000 COP sample operational cost
  const configPreview = useMemo(() => {
    if (!configDraft) return null;
    const sampleCOT = 50000;
    const sumPct =
      (configDraft.crecimiento_pct || 0) +
      (configDraft.margen_ganancia_pct || 0) +
      (configDraft.comision_pct || 0);
    if (sumPct >= 95) {
      return { invalid: true, sumPct };
    }
    const base = sampleCOT / (1 - sumPct / 100);
    const step = configDraft.redondeo_cop || 0;
    const finalPrice =
      step > 0 ? Math.ceil(base / step) * step : Math.round(base);
    const crec = Math.round(finalPrice * ((configDraft.crecimiento_pct || 0) / 100));
    const com = Math.round(finalPrice * ((configDraft.comision_pct || 0) / 100));
    const ganancia = finalPrice - sampleCOT - crec - com;
    return {
      invalid: false,
      sumPct,
      sampleCOT,
      finalPrice,
      crec,
      com,
      ganancia,
      margenReal: finalPrice > 0 ? (ganancia / finalPrice) * 100 : 0,
    };
  }, [configDraft]);

  const filteredOverview = useMemo(() => {
    if (!overview) return [];
    return overview.recetas.filter((r) => {
      if (search && !r.nombre.toLowerCase().includes(search.toLowerCase())) {
        return false;
      }
      if (statusFilter === "alerts") {
        return r.estado_margen === "alerta" || r.estado_margen === "perdida" || r.estado_margen === "atencion";
      }
      if (statusFilter === "incomplete") return r.costo_incompleto;
      if (statusFilter === "healthy") return r.estado_margen === "saludable";
      return true;
    });
  }, [overview, search, statusFilter]);

  if (loading && !overview) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-12 w-72" />
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <Skeleton className="h-24 rounded-card" />
          <Skeleton className="h-24 rounded-card" />
          <Skeleton className="h-24 rounded-card" />
          <Skeleton className="h-24 rounded-card" />
        </div>
        <Skeleton className="h-72 rounded-card" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Costos y Ganancia"
        subtitle="Precios en COP por margen real, cotizador y rentabilidad de tus recetas"
        actions={
          <SegmentedControl<CostTab>
            aria-label="Secciones de costos"
            value={tab}
            onChange={handleTabChange}
            options={[
              {
                value: "overview",
                label: (
                  <>
                    <TrendingUp className="w-4 h-4" /> Resumen
                  </>
                ),
              },
              {
                value: "quoter",
                label: (
                  <>
                    <Calculator className="w-4 h-4" /> Cotizador
                  </>
                ),
              },
              {
                value: "builder",
                label: (
                  <>
                    <Layers className="w-4 h-4" /> Arma tu torta
                  </>
                ),
              },
              {
                value: "config",
                label: (
                  <>
                    <Settings2 className="w-4 h-4" /> Configuración
                  </>
                ),
              },
            ]}
          />
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      {overview && !overview.configurado && tab !== "config" && (
        <Alert kind="info">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span>
              <strong>Configura tus criterios de costos en COP:</strong> tus tarifas (valor de tu hora, servicios, crecimiento y ganancia objetivo) inician en 0. Configúralas una vez para calcular precios reales.
            </span>
            <Button size="sm" onClick={() => handleTabChange("config")}>
              Ir a Configuración
            </Button>
          </div>
        </Alert>
      )}

      {/* ==================== TAB 1: RESUMEN ==================== */}
      {tab === "overview" && overview && (
        <div className="space-y-6">
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <StatCard
              to="/recipes"
              icon={<CheckCircle2 />}
              value={`${overview.resumen.recetas_costeadas}/${overview.resumen.total_recetas}`}
              label="Recetas costeadas"
              tone="mint"
            />
            <StatCard
              to="/costs?tab=config"
              icon={<Percent />}
              value={formatPct(overview.resumen.margen_promedio_pct)}
              label="Margen promedio real"
              tone="brand"
            />
            <StatCard
              to="/costs?tab=overview"
              icon={<AlertTriangle />}
              value={overview.resumen.recetas_en_alerta}
              label="Recetas en alerta"
              tone="cream"
            />
            <StatCard
              to="/ingredients"
              icon={<Wheat />}
              value={overview.resumen.ingredientes_sin_precio_count}
              label="Ingredientes sin precio"
              tone="sky"
            />
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="w-full sm:w-80">
              <SearchBar
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Buscar receta..."
                aria-label="Buscar receta"
              />
            </div>

            <SegmentedControl<OverviewFilter>
              aria-label="Filtrar recetas por estado de margen"
              value={statusFilter}
              onChange={setStatusFilter}
              options={[
                { value: "all", label: "Todas" },
                { value: "alerts", label: "Con alerta" },
                { value: "incomplete", label: "Sin precios" },
                { value: "healthy", label: "Saludables" },
              ]}
            />
          </div>

          {filteredOverview.length === 0 ? (
            <EmptyState
              icon={<Calculator />}
              title="Sin recetas para mostrar"
              description="Crea una receta o ajusta los filtros para ver su análisis de rentabilidad."
            />
          ) : (
            <DataTable
              headers={[
                { label: "Receta" },
                { label: "Costo bruto" },
                { label: "Costo operativo" },
                { label: "Precio sugerido" },
                { label: "Precio fijado" },
                { label: "Ganancia" },
                { label: "Estado" },
                { label: "", align: "right" },
              ]}
            >
              {filteredOverview.map((r) => {
                const meta =
                  marginStatusMeta[r.estado_margen] ?? marginStatusMeta.saludable;
                return (
                  <Tr key={r.receta_id}>
                    <Td>
                      <div className="space-y-0.5">
                        <Link
                          to={`/recipes/${r.receta_id}`}
                          className="font-medium text-txt-main hover:text-brand-700 transition-colors"
                        >
                          {r.nombre}
                        </Link>
                        <div className="flex flex-wrap items-center gap-1.5 text-caption text-txt-muted">
                          <span>
                            {r.rendimiento_base} {r.unidad_rendimiento}
                          </span>
                          {r.usa_estimados && (
                            <Badge size="sm" variant="accent">
                              Estimado
                            </Badge>
                          )}
                          {r.tiene_overrides && (
                            <Badge size="sm" variant="subtle">
                              Márgenes propios
                            </Badge>
                          )}
                        </div>
                      </div>
                    </Td>
                    <Td className="font-mono tabular-nums">
                      {formatCOP(r.costo_bruto)}
                    </Td>
                    <Td className="font-mono tabular-nums">
                      {formatCOP(r.costo_operativo_total)}
                    </Td>
                    <Td className="font-mono tabular-nums font-semibold text-brand-700">
                      {formatCOP(r.precio_sugerido)}
                    </Td>
                    <Td className="font-mono tabular-nums">
                      {r.precio_fijado ? (
                        formatCOP(r.precio_fijado)
                      ) : (
                        <span className="text-txt-light">—</span>
                      )}
                    </Td>
                    <Td className="font-mono tabular-nums">
                      <span
                        className={
                          r.ganancia_cop < 0
                            ? "text-danger font-semibold"
                            : "text-success font-semibold"
                        }
                      >
                        {formatCOP(r.ganancia_cop)}
                      </span>
                      <span className="block text-caption text-txt-muted">
                        {formatPct(r.margen_pct)}
                      </span>
                    </Td>
                    <Td>
                      <Badge size="sm" variant={meta.variant}>
                        {meta.label}
                      </Badge>
                    </Td>
                    <Td className="text-right">
                      <Button
                        size="sm"
                        variant="secondary"
                        onClick={() => openInQuoter(r.receta_id)}
                      >
                        Cotizar
                      </Button>
                    </Td>
                  </Tr>
                );
              })}
            </DataTable>
          )}
        </div>
      )}

      {/* ==================== TAB 2: COTIZADOR Y SIMULADOR ==================== */}
      {tab === "quoter" && (
        <div className="space-y-6">
          {recipes.length === 0 ? (
            <EmptyState
              icon={<Calculator />}
              title="Aún no tienes recetas"
              description="Crea tu primera receta para cotizarla y simular tu ganancia."
            />
          ) : (
            <div className="grid grid-cols-1 xl:grid-cols-12 gap-6 items-start">
              {/* Columna izquierda: controles */}
              <div className="xl:col-span-5 space-y-5">
                <Card className="space-y-4">
                  <CardHeader
                    title="Receta y tamaño del pedido"
                    icon={<Calculator />}
                    iconTone="default"
                  />

                  <Field label="Receta" htmlFor="q-receta">
                    <Select
                      id="q-receta"
                      value={selectedRecipeId}
                      onChange={(e) => setSelectedRecipeId(Number(e.target.value))}
                    >
                      {recipes.map((r) => (
                        <option key={r.id} value={r.id}>
                          {r.nombre} (base: {r.rendimiento_base}{" "}
                          {r.unidad_rendimiento})
                        </option>
                      ))}
                    </Select>
                  </Field>

                  <div className="space-y-3">
                    <Field label="Escalar por">
                      <SegmentedControl<"target_yield" | "factor" | "pan">
                        aria-label="Modo de escalado"
                        value={scaleMode}
                        onChange={(m) => {
                          setScaleMode(m);
                          if (m === "factor") setScaleValue(1);
                          else if (m === "target_yield" && selectedRecipe)
                            setScaleValue(selectedRecipe.rendimiento_base);
                        }}
                        options={[
                          {
                            value: "target_yield",
                            label: selectedRecipe?.unidad_rendimiento || "Porciones",
                          },
                          { value: "factor", label: "Factor (x)" },
                          { value: "pan", label: "Por molde" },
                        ]}
                      />
                    </Field>

                    {scaleMode === "pan" ? (
                      <PanConverterPanel
                        baseDiameter={selectedRecipe?.molde_diametro_cm}
                        baseHeight={selectedRecipe?.molde_alto_cm}
                        baseYield={selectedRecipe?.rendimiento_base}
                        yieldUnit={selectedRecipe?.unidad_rendimiento}
                        onFactorChange={(f, summary) => {
                          setScaleValue(f);
                          setPanSummary(summary);
                        }}
                      />
                    ) : (
                      <Field
                        label={
                          scaleMode === "factor"
                            ? "Multiplicador"
                            : `Cantidad (${selectedRecipe?.unidad_rendimiento || ""})`
                        }
                        htmlFor="q-scale-val"
                      >
                        <NumberInput
                          id="q-scale-val"
                          value={scaleValue}
                          onValueChange={setScaleValue}
                          placeholder="1"
                        />
                      </Field>
                    )}
                  </div>

                  <Field
                    label="Costo estimado rápido de materia prima (COP, opcional)"
                    htmlFor="q-est-mp"
                    hint="Si quieres cotizar rápido sin completar todos los ingredientes, ingresa un estimado para el lote base"
                  >
                    <NumberInput
                      id="q-est-mp"
                      value={quickEstimatedMP}
                      onValueChange={setQuickEstimatedMP}
                      placeholder="Ej. 25000"
                    />
                  </Field>
                </Card>

                <Card>
                  <CardHeader
                    title="Costos libres o estimados de este pedido"
                    icon={<Sparkles />}
                    iconTone="berry"
                  />
                  <FreeExtrasEditor
                    items={extrasPuntuales}
                    onChange={setExtrasPuntuales}
                    emptyText="Agrega cualquier costo puntual (topper, flores, domicilio, caja especial) sin modificar tu receta base."
                    addLabel="Agregar costo"
                  />
                </Card>

                <MarginControls
                  value={marginDraft}
                  onChange={(next) => {
                    setMarginDraft(next);
                    setMarginDirty(true);
                  }}
                  onReset={() => {
                    if (!overview) return;
                    setMarginDraft({
                      margen_ganancia_pct:
                        selectedRecipe?.margen_ganancia_pct ??
                        overview.config.margen_ganancia_pct,
                      crecimiento_pct:
                        selectedRecipe?.crecimiento_pct ??
                        overview.config.crecimiento_pct,
                      servicios_pct:
                        selectedRecipe?.servicios_pct ??
                        overview.config.servicios_pct,
                      comision_pct:
                        selectedRecipe?.comision_pct ??
                        overview.config.comision_pct,
                      precio_venta_simulado: selectedRecipe?.precio_venta_fijado,
                    });
                    setMarginDirty(false);
                  }}
                  onSaveMargins={handleSaveMarginsToRecipe}
                  onSaveFixedPrice={handleSaveFixedPriceToRecipe}
                  saving={savingRecipePricing}
                  showServicesPct={
                    (overview?.config.modo_servicios ?? "porcentaje") ===
                    "porcentaje"
                  }
                  dirty={marginDirty}
                />

                {quoteFeedback && <Alert kind="success">{quoteFeedback}</Alert>}
              </div>

              {/* Columna derecha: desglose visual + WhatsApp */}
              <div className="xl:col-span-7 space-y-5">
                {calculating && !quoteResult ? (
                  <Skeleton className="h-96 rounded-card" />
                ) : quoteResult ? (
                  <>
                    <CostBreakdownVisual result={quoteResult} />

                    <Card className="space-y-4">
                      <CardHeader
                        title="Resumen listo para WhatsApp"
                        icon={<Copy />}
                        iconTone="mint"
                        action={
                          <div className="flex flex-wrap items-center gap-2">
                            <Button
                              size="sm"
                              variant="secondary"
                              icon={<ClipboardList className="w-4 h-4" />}
                              onClick={handleCreateOrderFromQuote}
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

                      <div className="flex flex-wrap items-center gap-4 text-small">
                        <label className="inline-flex items-center gap-2 cursor-pointer text-txt-main">
                          <input
                            type="checkbox"
                            checked={waIncludeExtras}
                            onChange={(e) => {
                              setWaIncludeExtras(e.target.checked);
                              setWaEditedManually(false);
                            }}
                            className="accent-brand-600"
                          />
                          <span>Mencionar extras incluidos</span>
                        </label>

                        <div className="flex items-center gap-2">
                          <span className="text-caption text-txt-muted">
                            Anticipo (%):
                          </span>
                          <div className="w-24">
                            <NumberInput
                              aria-label="Porcentaje de anticipo"
                              value={waAnticipoPct}
                              onValueChange={(v) => {
                                setWaAnticipoPct(v);
                                setWaEditedManually(false);
                              }}
                              placeholder="50"
                            />
                          </div>
                        </div>
                      </div>

                      <Textarea
                        aria-label="Texto de cotización para WhatsApp"
                        value={waCustomText}
                        onChange={(e) => {
                          setWaCustomText(e.target.value);
                          setWaEditedManually(true);
                        }}
                        rows={7}
                        className="font-body text-small"
                      />
                    </Card>
                  </>
                ) : null}
              </div>
            </div>
          )}
        </div>
      )}

      {/* ==================== TAB 3: ARMA TU TORTA ==================== */}
      {tab === "builder" && overview && (
        <ModularCakeBuilder
          recipes={recipes}
          config={overview.config}
          onRecipeCreated={loadAll}
        />
      )}

      {/* ==================== TAB 4: CONFIGURACIÓN ==================== */}
      {tab === "config" && configDraft && (
        <form onSubmit={handleSaveConfig} className="space-y-6">
          {!configDraft.configurado && (
            <Alert kind="info">
              <strong>Primera configuración de costos:</strong> todos los parámetros inician en 0 para no asumir tus gastos reales. Llena los que apliquen a tu emprendimiento y guarda.
            </Alert>
          )}
          {configSavedMsg && <Alert kind="success">{configSavedMsg}</Alert>}

          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            <div className="lg:col-span-8 space-y-5">
              {/* Mano de obra */}
              <Card className="space-y-4">
                <CardHeader
                  title="Valor de tu tiempo (Mano de obra)"
                  icon={<Clock />}
                  iconTone="cream"
                />
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <Field
                    label="Tarifa por hora de trabajo activo (COP/h)"
                    htmlFor="cfg-tarifa"
                    hint="Cuánto vale 1 hora de tu preparación, armado y decoración"
                  >
                    <NumberInput
                      id="cfg-tarifa"
                      value={configDraft.tarifa_hora_trabajo}
                      onValueChange={(v) =>
                        setConfigDraft({
                          ...configDraft,
                          tarifa_hora_trabajo: v ?? 0,
                        })
                      }
                      placeholder="Ej. 15000"
                    />
                  </Field>

                  <Field
                    label="Redondeo comercial (COP hacia arriba)"
                    htmlFor="cfg-redondeo"
                    hint="Redondea el precio sugerido a un número limpio"
                  >
                    <Select
                      id="cfg-redondeo"
                      value={configDraft.redondeo_cop}
                      onChange={(e) =>
                        setConfigDraft({
                          ...configDraft,
                          redondeo_cop: Number(e.target.value),
                        })
                      }
                    >
                      <option value={0}>Sin redondeo (peso exacto)</option>
                      <option value={100}>Múltiplos de $ 100 COP</option>
                      <option value={500}>Múltiplos de $ 500 COP</option>
                      <option value={1000}>Múltiplos de $ 1.000 COP</option>
                    </Select>
                  </Field>
                </div>
              </Card>

              {/* Servicios */}
              <Card className="space-y-4">
                <CardHeader
                  title="Servicios y costos indirectos (gas, luz, agua, equipos)"
                  icon={<Flame />}
                  iconTone="sky"
                />

                <SegmentedControl<ServiceMode>
                  aria-label="Modo de cálculo de servicios"
                  value={configDraft.modo_servicios}
                  onChange={(m) =>
                    setConfigDraft({ ...configDraft, modo_servicios: m })
                  }
                  options={[
                    { value: "porcentaje", label: "Modo simple (% sobre MP)" },
                    {
                      value: "detallado",
                      label: "Modo detallado (horno + gastos fijos)",
                    },
                  ]}
                />

                {configDraft.modo_servicios === "porcentaje" ? (
                  <Field
                    label="Porcentaje de servicios sobre materia prima (%)"
                    htmlFor="cfg-srv-pct"
                    hint="Ej. 10% o 15% del valor de ingredientes para cubrir gas, luz, agua y desgaste"
                  >
                    <NumberInput
                      id="cfg-srv-pct"
                      value={configDraft.servicios_pct}
                      onValueChange={(v) =>
                        setConfigDraft({
                          ...configDraft,
                          servicios_pct: v ?? 0,
                        })
                      }
                      placeholder="0"
                    />
                  </Field>
                ) : (
                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                    <Field
                      label="Costo hora de horno (COP/h)"
                      htmlFor="cfg-horno"
                      hint="Gas/electricidad por hora de horneado"
                    >
                      <NumberInput
                        id="cfg-horno"
                        value={configDraft.costo_hora_horno}
                        onValueChange={(v) =>
                          setConfigDraft({
                            ...configDraft,
                            costo_hora_horno: v ?? 0,
                          })
                        }
                        placeholder="0"
                      />
                    </Field>
                    <Field
                      label="Gastos fijos mensuales (COP)"
                      htmlFor="cfg-fijos"
                      hint="Arriendo, internet, luz base, apps..."
                    >
                      <NumberInput
                        id="cfg-fijos"
                        value={configDraft.gastos_fijos_mensuales}
                        onValueChange={(v) =>
                          setConfigDraft({
                            ...configDraft,
                            gastos_fijos_mensuales: v ?? 0,
                          })
                        }
                        placeholder="0"
                      />
                    </Field>
                    <Field
                      label="Horas productivas al mes"
                      htmlFor="cfg-horas-mes"
                      hint="Para prorratear los gastos fijos"
                    >
                      <NumberInput
                        id="cfg-horas-mes"
                        value={configDraft.horas_productivas_mes}
                        onValueChange={(v) =>
                          setConfigDraft({
                            ...configDraft,
                            horas_productivas_mes: v ?? 0,
                          })
                        }
                        placeholder="0"
                      />
                    </Field>
                  </div>
                )}
              </Card>

              {/* Márgenes */}
              <Card className="space-y-4">
                <CardHeader
                  title="Márgenes reales sobre venta, crecimiento e imprevistos"
                  icon={<Percent />}
                  iconTone="mint"
                />
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                  <Field
                    label="Ganancia objetivo (% sobre venta)"
                    htmlFor="cfg-ganancia"
                  >
                    <NumberInput
                      id="cfg-ganancia"
                      value={configDraft.margen_ganancia_pct}
                      onValueChange={(v) =>
                        setConfigDraft({
                          ...configDraft,
                          margen_ganancia_pct: v ?? 0,
                        })
                      }
                      placeholder="0"
                    />
                  </Field>
                  <Field
                    label="Fondo de crecimiento (% sobre venta)"
                    htmlFor="cfg-crecimiento"
                    hint="Para equipos, moldes, cursos o marketing"
                  >
                    <NumberInput
                      id="cfg-crecimiento"
                      value={configDraft.crecimiento_pct}
                      onValueChange={(v) =>
                        setConfigDraft({
                          ...configDraft,
                          crecimiento_pct: v ?? 0,
                        })
                      }
                      placeholder="0"
                    />
                  </Field>
                  <Field
                    label="Margen mínimo de alerta (%)"
                    htmlFor="cfg-min-alerta"
                    hint="Dispara alerta si un precio fijado cae debajo"
                  >
                    <NumberInput
                      id="cfg-min-alerta"
                      value={configDraft.margen_minimo_alerta_pct}
                      onValueChange={(v) =>
                        setConfigDraft({
                          ...configDraft,
                          margen_minimo_alerta_pct: v ?? 0,
                        })
                      }
                      placeholder="0"
                    />
                  </Field>
                  <Field
                    label="Imprevistos / merma de cocina (%)"
                    htmlFor="cfg-merma"
                    hint="% adicional sobre materia prima"
                  >
                    <NumberInput
                      id="cfg-merma"
                      value={configDraft.merma_cocina_pct}
                      onValueChange={(v) =>
                        setConfigDraft({
                          ...configDraft,
                          merma_cocina_pct: v ?? 0,
                        })
                      }
                      placeholder="0"
                    />
                  </Field>
                  <Field
                    label="Comisión / pasarela (% sobre venta)"
                    htmlFor="cfg-comision"
                    hint="Opcional: datáfono, apps o impuestos"
                  >
                    <NumberInput
                      id="cfg-comision"
                      value={configDraft.comision_pct}
                      onValueChange={(v) =>
                        setConfigDraft({
                          ...configDraft,
                          comision_pct: v ?? 0,
                        })
                      }
                      placeholder="0"
                    />
                  </Field>
                </div>
              </Card>

              <div className="flex justify-end">
                <Button
                  type="submit"
                  icon={<Save className="w-4 h-4" />}
                  loading={savingConfig}
                  disabled={Boolean(configPreview?.invalid)}
                >
                  Guardar configuración
                </Button>
              </div>
            </div>

            {/* Vista previa en vivo */}
            <div className="lg:col-span-4">
              <Card tone="tint" className="space-y-4 sticky top-4">
                <CardHeader
                  title="Ejemplo en vivo (Margen real)"
                  icon={<TrendingUp />}
                  iconTone="default"
                />
                <p className="text-caption text-txt-muted">
                  Si una torta tiene un costo operativo total de{" "}
                  <strong className="font-mono text-txt-main">$ 50.000</strong>{" "}
                  con tus porcentajes actuales:
                </p>

                {configPreview?.invalid ? (
                  <Alert kind="danger">
                    Ganancia + Crecimiento + Comisión suman{" "}
                    {formatPct(configPreview.sumPct)}. Deben sumar menos de 95%.
                  </Alert>
                ) : configPreview && !configPreview.invalid && configPreview.finalPrice !== undefined ? (
                  <div className="space-y-2.5 text-small">
                    <div className="rounded-control bg-surface border border-brand-light p-3">
                      <p className="text-caption text-txt-muted">
                        Precio sugerido
                      </p>
                      <p className="font-heading text-title font-mono tabular-nums text-brand-700">
                        {formatCOP(configPreview.finalPrice)}
                      </p>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-txt-muted">Costos operativos</span>
                      <span className="font-mono tabular-nums text-txt-main">
                        {formatCOP(configPreview.sampleCOT)}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-txt-muted">Fondo crecimiento</span>
                      <span className="font-mono tabular-nums text-brand-700">
                        {formatCOP(configPreview.crec)}
                      </span>
                    </div>
                    {(configPreview.com ?? 0) > 0 && (
                      <div className="flex justify-between">
                        <span className="text-txt-muted">Comisión</span>
                        <span className="font-mono tabular-nums text-txt-main">
                          {formatCOP(configPreview.com)}
                        </span>
                      </div>
                    )}
                    <div className="flex justify-between pt-2 border-t border-brand-light font-semibold">
                      <span className="text-txt-main">Ganancia neta</span>
                      <span className="font-mono tabular-nums text-success">
                        {formatCOP(configPreview.ganancia)} (
                        {formatPct(configPreview.margenReal)})
                      </span>
                    </div>
                  </div>
                ) : null}
              </Card>
            </div>
          </div>
        </form>
      )}
    </div>
  );
}
