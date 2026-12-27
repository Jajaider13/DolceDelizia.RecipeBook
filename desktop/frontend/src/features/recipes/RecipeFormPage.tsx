import { useEffect, useRef, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import {
  BookOpen,
  Calculator,
  Crop,
  ImagePlus,
  Layers,
  ListOrdered,
  Plus,
  Trash2,
  Upload,
  Wheat,
} from "lucide-react";
import { ingredientsApi } from "../ingredients/api";
import type { Ingredient } from "../ingredients/types";
import type { ExtraCostItem } from "../costing/types";
import { FreeExtrasEditor } from "../costing/components/FreeExtrasEditor";
import { recipesApi } from "./api";
import { mediaUrl } from "../../api/client";
import type {
  Recipe,
  RecipeIngredient,
  RecipeStep,
  RecipeSubRecipe,
} from "./types";
import {
  Alert,
  Badge,
  Button,
  ButtonLink,
  Card,
  CardHeader,
  Field,
  IconButton,
  ImageCropModal,
  Input,
  NumberInput,
  PageHeader,
  Select,
  Skeleton,
  Textarea,
  type BadgeVariant,
} from "../../components";

const unitBadge: Record<string, BadgeVariant> = {
  g: "brand",
  ml: "sky",
  ud: "accent",
};

const yieldUnits = ["porciones", "g", "ml", "ud"];

export function RecipeFormPage() {
  const { id } = useParams();
  const isEdit = Boolean(id);
  const navigate = useNavigate();

  const [catalogIngredients, setCatalogIngredients] = useState<Ingredient[]>([]);
  const [catalogRecipes, setCatalogRecipes] = useState<Recipe[]>([]);

  const [nombre, setNombre] = useState("");
  const [descripcion, setDescripcion] = useState("");
  const [clasificacion, setClasificacion] = useState("pasteleria");
  const [rendimientoBase, setRendimientoBase] = useState<number | undefined>(1);
  const [unidadRendimiento, setUnidadRendimiento] = useState("porciones");

  const [ingredientes, setIngredientes] = useState<RecipeIngredient[]>([]);
  const [subRecetas, setSubRecetas] = useState<RecipeSubRecipe[]>([]);
  const [pasos, setPasos] = useState<RecipeStep[]>([]);

  const [tiempoActivoMin, setTiempoActivoMin] = useState<number | undefined>(0);
  const [tiempoHornoMin, setTiempoHornoMin] = useState<number | undefined>(0);
  const [sobreescribirTiempoSub, setSobreescribirTiempoSub] = useState(false);
  const [costoEstimadoRapido, setCostoEstimadoRapido] = useState<number | undefined>(undefined);
  const [precioVentaFijado, setPrecioVentaFijado] = useState<number | undefined>(undefined);
  const [moldeDiametroCm, setMoldeDiametroCm] = useState<number | undefined>(undefined);
  const [moldeAltoCm, setMoldeAltoCm] = useState<number | undefined>(undefined);
  const [costosExtra, setCostosExtra] = useState<ExtraCostItem[]>([]);

  const [existingImageUrl, setExistingImageUrl] = useState("");
  const [rawImageFile, setRawImageFile] = useState<File | null>(null);
  const [cropOpen, setCropOpen] = useState(false);
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreview, setImagePreview] = useState<string | null>(null);
  const [removeImage, setRemoveImage] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const loadData = async () => {
      setLoading(true);
      setError(null);
      try {
        const [ings, recs] = await Promise.all([
          ingredientsApi.list(),
          recipesApi.list(),
        ]);
        setCatalogIngredients(ings);
        setCatalogRecipes(recs.filter((r) => r.id !== Number(id)));

        if (isEdit && id) {
          const rec = await recipesApi.getById(Number(id));
          setNombre(rec.nombre);
          setDescripcion(rec.descripcion ?? "");
          setClasificacion(rec.clasificacion);
          setRendimientoBase(rec.rendimiento_base);
          setUnidadRendimiento(rec.unidad_rendimiento);
          setExistingImageUrl(rec.imagen_url ?? "");
          setIngredientes(rec.ingredientes ?? []);
          setSubRecetas(rec.sub_recetas ?? []);
          setPasos(rec.pasos ?? []);
          setTiempoActivoMin(rec.tiempo_activo_min ?? 0);
          setTiempoHornoMin(rec.tiempo_horno_min ?? 0);
          setSobreescribirTiempoSub(Boolean(rec.sobreescribir_tiempo_subrecetas));
          setCostoEstimadoRapido(rec.costo_estimado_rapido);
          setPrecioVentaFijado(rec.precio_venta_fijado);
          setMoldeDiametroCm(rec.molde_diametro_cm ?? undefined);
          setMoldeAltoCm(rec.molde_alto_cm ?? undefined);
          setCostosExtra(rec.costos_extra ?? []);
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : "Error cargando datos");
      } finally {
        setLoading(false);
      }
    };

    loadData();
  }, [id, isEdit]);

  useEffect(() => {
    return () => {
      if (imagePreview) URL.revokeObjectURL(imagePreview);
    };
  }, [imagePreview]);

  const handlePickImage = (file: File | null | undefined) => {
    if (!file) return;
    if (file.size > 25 * 1024 * 1024) {
      setError("La imagen supera el tamaño máximo de 25 MB.");
      return;
    }
    if (!["image/jpeg", "image/png", "image/webp"].includes(file.type)) {
      setError("Formato no soportado. Usa una imagen JPG, PNG o WebP.");
      return;
    }
    setError(null);
    setRawImageFile(file);
    setCropOpen(true);
    if (fileInputRef.current) fileInputRef.current.value = "";
  };

  const handleCropConfirm = (cropped: File) => {
    if (imagePreview) URL.revokeObjectURL(imagePreview);
    setImageFile(cropped);
    setImagePreview(URL.createObjectURL(cropped));
    setRemoveImage(false);
    setCropOpen(false);
  };

  const handleClearImage = () => {
    if (imagePreview) URL.revokeObjectURL(imagePreview);
    setRawImageFile(null);
    setImageFile(null);
    setImagePreview(null);
    setRemoveImage(true);
    if (fileInputRef.current) fileInputRef.current.value = "";
  };

  const activePhotoSrc =
    imagePreview ?? (!removeImage && existingImageUrl ? mediaUrl(existingImageUrl) : null);

  const addIngredientRow = () => {
    const first = catalogIngredients[0];
    if (!first) return;
    setIngredientes((prev) => [
      ...prev,
      {
        ingrediente_id: first.id,
        cantidad: 100,
        unidad: first.unidad_base,
        notas: "",
      },
    ]);
  };

  const updateIngredientRow = (
    index: number,
    patch: Partial<RecipeIngredient>,
  ) => {
    setIngredientes((prev) =>
      prev.map((row, i) => (i === index ? { ...row, ...patch } : row)),
    );
  };

  const removeIngredientRow = (index: number) => {
    setIngredientes((prev) => prev.filter((_, i) => i !== index));
  };

  const addSubRecipeRow = () => {
    const first = catalogRecipes[0];
    if (!first) return;
    setSubRecetas((prev) => [
      ...prev,
      { sub_receta_id: first.id, cantidad: 100, notas: "" },
    ]);
  };

  const updateSubRecipeRow = (
    index: number,
    patch: Partial<RecipeSubRecipe>,
  ) => {
    setSubRecetas((prev) =>
      prev.map((row, i) => (i === index ? { ...row, ...patch } : row)),
    );
  };

  const removeSubRecipeRow = (index: number) => {
    setSubRecetas((prev) => prev.filter((_, i) => i !== index));
  };

  const addStepRow = () => {
    setPasos((prev) => [...prev, { orden: prev.length + 1, instruccion: "" }]);
  };

  const updateStepRow = (index: number, instruccion: string) => {
    setPasos((prev) =>
      prev.map((row, i) => (i === index ? { ...row, instruccion } : row)),
    );
  };

  const removeStepRow = (index: number) => {
    setPasos((prev) =>
      prev
        .filter((_, i) => i !== index)
        .map((row, i) => ({ ...row, orden: i + 1 })),
    );
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (!rendimientoBase || rendimientoBase <= 0) {
      setError("El rendimiento base debe ser mayor a 0.");
      return;
    }
    if (ingredientes.some((row) => !row.cantidad || row.cantidad <= 0)) {
      setError("Todas las cantidades de ingredientes deben ser mayores a 0.");
      return;
    }
    if (subRecetas.some((row) => !row.cantidad || row.cantidad <= 0)) {
      setError("Todas las cantidades de sub-recetas deben ser mayores a 0.");
      return;
    }

    setSaving(true);

    const payload = {
      nombre: nombre.trim(),
      descripcion: descripcion.trim(),
      clasificacion,
      rendimiento_base: rendimientoBase,
      unidad_rendimiento: unidadRendimiento.trim(),
      tiempo_activo_min: tiempoActivoMin ?? 0,
      tiempo_horno_min: tiempoHornoMin ?? 0,
      sobreescribir_tiempo_subrecetas: sobreescribirTiempoSub,
      costo_estimado_rapido:
        costoEstimadoRapido && costoEstimadoRapido > 0 ? costoEstimadoRapido : null,
      precio_venta_fijado:
        precioVentaFijado && precioVentaFijado > 0 ? precioVentaFijado : null,
      molde_diametro_cm:
        moldeDiametroCm && moldeDiametroCm > 0 ? moldeDiametroCm : null,
      molde_alto_cm: moldeAltoCm && moldeAltoCm > 0 ? moldeAltoCm : null,
      ingredientes: ingredientes.map((row) => {
        const found = catalogIngredients.find((i) => i.id === row.ingrediente_id);
        return {
          ...row,
          unidad: found?.unidad_base ?? row.unidad,
        };
      }),
      sub_recetas: subRecetas,
      pasos: pasos.map((p, idx) => ({
        orden: idx + 1,
        instruccion: p.instruccion.trim(),
      })),
      costos_extra: costosExtra
        .filter((e) => e.nombre.trim() !== "")
        .map((e) => ({ ...e, nombre: e.nombre.trim() })),
    };

    try {
      const saved =
        isEdit && id
          ? await recipesApi.update(Number(id), payload)
          : await recipesApi.create(payload);

      if (imageFile) {
        await recipesApi.uploadImage(saved.id, imageFile);
      } else if (isEdit && removeImage && existingImageUrl) {
        await recipesApi.deleteImage(saved.id);
      }

      navigate("/recipes");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error guardando receta");
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-12 w-64" />
        <Skeleton className="h-56 w-full rounded-card" />
        <Skeleton className="h-40 w-full rounded-card" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title={isEdit ? "Editar receta" : "Nueva receta"}
        subtitle="Define rendimiento, ingredientes, sub-recetas y pasos"
        backTo="/recipes"
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <form onSubmit={handleSubmit} className="space-y-6">
        <Card>
          <CardHeader title="Datos generales" icon={<BookOpen />} iconTone="default" />
          <div className="space-y-4">
            <div className="grid grid-cols-1 md:grid-cols-12 gap-4 items-start">
              <Field label="Nombre" htmlFor="rec-nombre" className="md:col-span-5">
                <Input
                  id="rec-nombre"
                  type="text"
                  required
                  value={nombre}
                  onChange={(e) => setNombre(e.target.value)}
                  placeholder="Ej. Torta de Chocolate"
                />
              </Field>

              <Field label="Clasificación" htmlFor="rec-clas" className="md:col-span-3">
                <Select
                  id="rec-clas"
                  value={clasificacion}
                  onChange={(e) => setClasificacion(e.target.value)}
                >
                  <option value="pasteleria">Pastelería</option>
                  <option value="panaderia">Panadería</option>
                  <option value="rellenos">Rellenos</option>
                  <option value="coberturas">Coberturas</option>
                  <option value="masas">Masas</option>
                </Select>
              </Field>

              <Field label="Base" htmlFor="rec-base" className="md:col-span-2">
                <NumberInput
                  id="rec-base"
                  required
                  value={rendimientoBase}
                  onValueChange={setRendimientoBase}
                  placeholder="1"
                />
              </Field>

              <Field label="Unidad" htmlFor="rec-unidad" className="md:col-span-2">
                <Select
                  id="rec-unidad"
                  value={unidadRendimiento}
                  onChange={(e) => setUnidadRendimiento(e.target.value)}
                >
                  {yieldUnits.map((u) => (
                    <option key={u} value={u}>
                      {u}
                    </option>
                  ))}
                  {!yieldUnits.includes(unidadRendimiento) && unidadRendimiento && (
                    <option value={unidadRendimiento}>{unidadRendimiento}</option>
                  )}
                </Select>
              </Field>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-12 gap-4 items-start">
              <Field
                label="Descripción"
                htmlFor="rec-desc"
                className="md:col-span-8"
              >
                <Textarea
                  id="rec-desc"
                  value={descripcion}
                  onChange={(e) => setDescripcion(e.target.value)}
                  placeholder="Notas breves sobre textura, horneado o presentación..."
                  className="h-48 resize-none"
                />
              </Field>

              <div className="md:col-span-4 space-y-1.5">
                <span className="block text-small font-medium text-txt-main">
                  Foto de la receta
                </span>
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/jpeg,image/png,image/webp"
                  className="hidden"
                  onChange={(e) => handlePickImage(e.target.files?.[0])}
                />
                {activePhotoSrc ? (
                  <div className="relative h-48 w-full overflow-hidden rounded-control border border-brand-light bg-surface-subtle">
                    <img
                      src={activePhotoSrc}
                      alt="Vista previa de la receta"
                      className="w-full h-full object-cover block"
                    />
                    <div className="absolute bottom-2 right-2 flex items-center gap-1.5">
                      {rawImageFile && (
                        <Button
                          size="sm"
                          variant="secondary"
                          icon={<Crop className="w-3.5 h-3.5" />}
                          onClick={() => setCropOpen(true)}
                        >
                          Recortar
                        </Button>
                      )}
                      <Button
                        size="sm"
                        variant="secondary"
                        icon={<Upload className="w-3.5 h-3.5" />}
                        onClick={() => fileInputRef.current?.click()}
                      >
                        Cambiar
                      </Button>
                      <IconButton
                        size="sm"
                        variant="danger"
                        aria-label="Quitar foto"
                        onClick={handleClearImage}
                        className="bg-surface/90"
                      >
                        <Trash2 className="w-4 h-4" />
                      </IconButton>
                    </div>
                  </div>
                ) : (
                  <button
                    type="button"
                    onClick={() => fileInputRef.current?.click()}
                    onDragOver={(e) => e.preventDefault()}
                    onDrop={(e) => {
                      e.preventDefault();
                      handlePickImage(e.dataTransfer.files?.[0]);
                    }}
                    className="flex h-48 flex-col items-center justify-center gap-1.5 w-full rounded-control border border-dashed border-brand-medium bg-surface-subtle/60 hover:bg-brand-50 text-txt-muted transition-colors cursor-pointer px-3 text-center"
                  >
                    <ImagePlus className="w-6 h-6 text-brand-500" aria-hidden />
                    <span className="text-small font-medium text-txt-main">
                      Subir foto local
                    </span>
                    <span className="text-caption text-txt-muted">
                      JPG, PNG o WebP · se ajusta y recorta a 16:10
                    </span>
                  </button>
                )}
              </div>
            </div>
          </div>
        </Card>

        <div className="grid grid-cols-1 xl:grid-cols-2 gap-6 items-start">
          <Card>
            <CardHeader
              title="Ingredientes"
              icon={<Wheat />}
              iconTone="mint"
              action={
                <Button
                  variant="mint"
                  size="sm"
                  icon={<Plus className="w-3.5 h-3.5" />}
                  onClick={addIngredientRow}
                  disabled={catalogIngredients.length === 0}
                >
                  Agregar
                </Button>
              }
            />

            {ingredientes.length === 0 ? (
              <p className="text-small text-txt-muted">Sin ingredientes directos.</p>
            ) : (
              <div className="space-y-3">
                {ingredientes.map((row, idx) => {
                  const found = catalogIngredients.find(
                    (i) => i.id === row.ingrediente_id,
                  );
                  const unit = found?.unidad_base ?? row.unidad;
                  return (
                    <div
                      key={idx}
                      className="grid grid-cols-[minmax(0,1.4fr)_minmax(0,0.9fr)_minmax(0,1fr)_auto] gap-2 items-center"
                    >
                      <Select
                        aria-label="Ingrediente"
                        value={row.ingrediente_id}
                        onChange={(e) => {
                          const ingId = Number(e.target.value);
                          const selected = catalogIngredients.find(
                            (i) => i.id === ingId,
                          );
                          updateIngredientRow(idx, {
                            ingrediente_id: ingId,
                            unidad: selected?.unidad_base ?? row.unidad,
                          });
                        }}
                      >
                        {catalogIngredients.map((ing) => (
                          <option key={ing.id} value={ing.id}>
                            {ing.nombre} ({ing.unidad_base})
                          </option>
                        ))}
                      </Select>

                      <div className="flex items-center h-10 rounded-control border border-brand-light bg-surface px-2.5 gap-1.5 focus-within:border-brand-500 focus-within:ring-2 focus-within:ring-brand-300/45 transition-colors">
                        <NumberInput
                          unstyled
                          required
                          aria-label="Cantidad"
                          value={row.cantidad || undefined}
                          onValueChange={(val) =>
                            updateIngredientRow(idx, {
                              cantidad: val ?? 0,
                            })
                          }
                          placeholder="0"
                          className="w-full min-w-0 bg-transparent text-small font-mono text-txt-main focus:outline-none"
                        />
                        <Badge
                          size="sm"
                          variant={unitBadge[unit] ?? "brand"}
                          className="font-mono shrink-0"
                        >
                          {unit}
                        </Badge>
                      </div>

                      <Input
                        type="text"
                        placeholder="Notas"
                        aria-label="Notas"
                        value={row.notas ?? ""}
                        onChange={(e) =>
                          updateIngredientRow(idx, { notas: e.target.value })
                        }
                      />

                      <IconButton
                        size="md"
                        variant="danger"
                        aria-label="Quitar ingrediente"
                        onClick={() => removeIngredientRow(idx)}
                      >
                        <Trash2 className="w-4 h-4" />
                      </IconButton>
                    </div>
                  );
                })}
              </div>
            )}
          </Card>

          <Card>
            <CardHeader
              title="Sub-recetas"
              icon={<Layers />}
              iconTone="sky"
              action={
                <Button
                  variant="secondary"
                  size="sm"
                  icon={<Plus className="w-3.5 h-3.5" />}
                  onClick={addSubRecipeRow}
                  disabled={catalogRecipes.length === 0}
                >
                  Agregar
                </Button>
              }
            />

            {subRecetas.length === 0 ? (
              <p className="text-small text-txt-muted">Sin sub-recetas.</p>
            ) : (
              <div className="space-y-3">
                {subRecetas.map((row, idx) => (
                  <div
                    key={idx}
                    className="grid grid-cols-[minmax(0,1.4fr)_minmax(0,0.75fr)_minmax(0,1fr)_auto] gap-2 items-center"
                  >
                    <Select
                      aria-label="Sub-receta"
                      value={row.sub_receta_id}
                      onChange={(e) =>
                        updateSubRecipeRow(idx, {
                          sub_receta_id: Number(e.target.value),
                        })
                      }
                    >
                      {catalogRecipes.map((rec) => (
                        <option key={rec.id} value={rec.id}>
                          {rec.nombre} (base: {rec.rendimiento_base}{" "}
                          {rec.unidad_rendimiento})
                        </option>
                      ))}
                    </Select>

                    <NumberInput
                      required
                      aria-label="Cantidad sub-receta"
                      value={row.cantidad || undefined}
                      onValueChange={(val) =>
                        updateSubRecipeRow(idx, { cantidad: val ?? 0 })
                      }
                      placeholder="0"
                    />

                    <Input
                      type="text"
                      placeholder="Notas"
                      aria-label="Notas sub-receta"
                      value={row.notas ?? ""}
                      onChange={(e) =>
                        updateSubRecipeRow(idx, { notas: e.target.value })
                      }
                    />

                    <IconButton
                      size="md"
                      variant="danger"
                      aria-label="Quitar sub-receta"
                      onClick={() => removeSubRecipeRow(idx)}
                    >
                      <Trash2 className="w-4 h-4" />
                    </IconButton>
                  </div>
                ))}
              </div>
            )}
          </Card>
        </div>

        <Card>
          <CardHeader
            title="Pasos"
            icon={<ListOrdered />}
            iconTone="cream"
            action={
              <Button
                variant="accent"
                size="sm"
                icon={<Plus className="w-3.5 h-3.5" />}
                onClick={addStepRow}
              >
                Agregar paso
              </Button>
            }
          />

          {pasos.length === 0 ? (
            <p className="text-small text-txt-muted">Sin pasos registrados.</p>
          ) : (
            <div className="space-y-3">
              {pasos.map((step, idx) => (
                <div key={idx} className="flex items-center gap-2.5">
                  <span className="flex items-center justify-center w-8 h-8 rounded-control bg-brand-100 text-brand-700 font-heading text-small shrink-0">
                    {idx + 1}
                  </span>
                  <Input
                    type="text"
                    required
                    value={step.instruccion}
                    onChange={(e) => updateStepRow(idx, e.target.value)}
                    placeholder="Describe la instrucción..."
                  />
                  <IconButton
                    size="md"
                    variant="danger"
                    aria-label={`Quitar paso ${idx + 1}`}
                    onClick={() => removeStepRow(idx)}
                  >
                    <Trash2 className="w-4 h-4" />
                  </IconButton>
                </div>
              ))}
            </div>
          )}
        </Card>

        <Card className="space-y-5">
          <CardHeader
            title="Tiempos, Costos extra y Precio (COP)"
            icon={<Calculator />}
            iconTone="berry"
          />

          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <Field
              label="Tiempo activo (min)"
              htmlFor="rec-t-activo"
              hint="Preparación, armado y decoración"
            >
              <NumberInput
                id="rec-t-activo"
                value={tiempoActivoMin}
                onValueChange={setTiempoActivoMin}
                placeholder="0"
              />
            </Field>

            <Field
              label="Tiempo de horno (min)"
              htmlFor="rec-t-horno"
              hint="Uso de horno o equipo"
            >
              <NumberInput
                id="rec-t-horno"
                value={tiempoHornoMin}
                onValueChange={setTiempoHornoMin}
                placeholder="0"
              />
            </Field>

            <Field
              label="Costo estimado rápido MP (COP)"
              htmlFor="rec-est-mp"
              hint="Opcional si aún faltan precios de ingredientes"
            >
              <NumberInput
                id="rec-est-mp"
                value={costoEstimadoRapido}
                onValueChange={setCostoEstimadoRapido}
                placeholder="Opcional"
              />
            </Field>

            <Field
              label="Precio de venta fijado (COP)"
              htmlFor="rec-precio-fijo"
              hint="Opcional: a cuánto vendes el rendimiento base"
            >
              <NumberInput
                id="rec-precio-fijo"
                value={precioVentaFijado}
                onValueChange={setPrecioVentaFijado}
                placeholder="Opcional"
              />
            </Field>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Field
              label="Diámetro molde redondo base (cm)"
              htmlFor="rec-molde-d"
              hint="Opcional: precarga el conversor de moldes al escalar o cotizar"
            >
              <NumberInput
                id="rec-molde-d"
                value={moldeDiametroCm}
                onValueChange={setMoldeDiametroCm}
                placeholder="Ej. 20"
              />
            </Field>
            <Field
              label="Alto molde redondo base (cm)"
              htmlFor="rec-molde-h"
              hint="Opcional: útil si trabajas tortas altas (8, 10, 12 cm)"
            >
              <NumberInput
                id="rec-molde-h"
                value={moldeAltoCm}
                onValueChange={setMoldeAltoCm}
                placeholder="Ej. 8"
              />
            </Field>
          </div>

          <label className="inline-flex items-center gap-2 text-small text-txt-main cursor-pointer">
            <input
              type="checkbox"
              checked={sobreescribirTiempoSub}
              onChange={(e) => setSobreescribirTiempoSub(e.target.checked)}
              className="accent-brand-600"
            />
            <span>
              Usar solo estos tiempos (no sumar automáticamente los tiempos de las sub-recetas)
            </span>
          </label>

          <div className="pt-3 border-t border-brand-light">
            <FreeExtrasEditor
              title="Costos extra / empaques / estimados de esta receta"
              items={costosExtra}
              onChange={setCostosExtra}
              emptyText="Agrega cajas, bases, cintas, decoración o cualquier costo estimado asociado a esta receta."
              addLabel="Agregar costo extra"
            />
          </div>
        </Card>

        <div className="sticky bottom-0 flex items-center justify-between gap-3 rounded-card border border-brand-light bg-surface/92 backdrop-blur-md px-5 py-3.5 shadow-soft">
          <p className="hidden sm:block text-caption text-txt-muted">
            Los cambios se guardarán en tu recetario
          </p>
          <div className="flex items-center gap-2.5 ml-auto">
            <ButtonLink to="/recipes" variant="secondary">
              Cancelar
            </ButtonLink>
            <Button type="submit" loading={saving}>
              Guardar receta
            </Button>
          </div>
        </div>
      </form>

      <ImageCropModal
        open={cropOpen}
        file={rawImageFile}
        defaultPreset="16:10"
        title="Recortar foto de la receta"
        onCancel={() => setCropOpen(false)}
        onConfirm={handleCropConfirm}
      />
    </div>
  );
}
