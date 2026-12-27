import { useEffect, useMemo, useRef, useState } from "react";
import { AlertTriangle, Heart, ImagePlus, Plus, Sparkles, Trash2, Upload } from "lucide-react";
import type { Recipe } from "../recipes/types";
import type { Client } from "../clients/types";
import { costingApi } from "../costing/api";
import { mediaUrl } from "../../api/client";
import { formatCOP, formatPct } from "../../lib/currency";
import { computeOrderDraftTotals } from "./orderUtils";
import type {
  DeliveryType,
  Order,
  OrderItem,
  OrderStatus,
  PrefillOrderState,
  SaveOrderInput,
} from "./types";
import {
  Alert,
  Badge,
  Button,
  Field,
  IconButton,
  ImageCropModal,
  Input,
  Modal,
  NumberInput,
  SegmentedControl,
  Select,
  Textarea,
} from "../../components";

interface Props {
  open: boolean;
  initial?: Order | null;
  prefill?: PrefillOrderState | null;
  recipes: Recipe[];
  clients: Client[];
  onClose: () => void;
  onSave: (
    data: SaveOrderInput,
    imageAction?: { upload?: File | null; remove?: boolean },
  ) => Promise<void>;
}

export function OrderModal({
  open,
  initial,
  prefill,
  recipes,
  clients,
  onClose,
  onSave,
}: Props) {
  const [clienteId, setClienteId] = useState<number | null>(null);
  const [clienteNombre, setClienteNombre] = useState("");
  const [clienteTelefono, setClienteTelefono] = useState("");
  const [estado, setEstado] = useState<OrderStatus>("cotizado");
  const [fechaEntrega, setFechaEntrega] = useState("");
  const [horaEntrega, setHoraEntrega] = useState("");
  const [tipoEntrega, setTipoEntrega] = useState<DeliveryType>("recoge");
  const [direccionEntrega, setDireccionEntrega] = useState("");
  const [tematica, setTematica] = useState("");
  const [dedicatoria, setDedicatoria] = useState("");
  const [notas, setNotas] = useState("");
  const [descuento, setDescuento] = useState<number | undefined>(0);
  const [items, setItems] = useState<OrderItem[]>([]);

  const [rawImage, setRawImage] = useState<File | null>(null);
  const [cropOpen, setCropOpen] = useState(false);
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreview, setImagePreview] = useState<string | null>(null);
  const [removeImage, setRemoveImage] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);

  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setError(null);
    setRawImage(null);
    setImageFile(null);
    setImagePreview(null);
    setRemoveImage(false);

    if (initial) {
      setClienteId(initial.cliente_id ?? null);
      setClienteNombre(initial.cliente_nombre);
      setClienteTelefono(initial.cliente_telefono ?? "");
      setEstado(initial.estado);
      setFechaEntrega(initial.fecha_entrega ?? "");
      setHoraEntrega(initial.hora_entrega ?? "");
      setTipoEntrega(initial.tipo_entrega ?? "recoge");
      setDireccionEntrega(initial.direccion_entrega ?? "");
      setTematica(initial.tematica ?? "");
      setDedicatoria(initial.dedicatoria ?? "");
      setNotas(initial.notas ?? "");
      setDescuento(initial.descuento_cop ?? 0);
      setItems(initial.items.map((it) => ({ ...it })));
    } else if (prefill) {
      setClienteId(prefill.cliente_id ?? null);
      setClienteNombre(prefill.cliente_nombre ?? "");
      setClienteTelefono(prefill.cliente_telefono ?? "");
      setEstado("cotizado");
      setFechaEntrega("");
      setHoraEntrega("");
      setTipoEntrega(prefill.direccion_entrega ? "domicilio" : "recoge");
      setDireccionEntrega(prefill.direccion_entrega ?? "");
      setTematica("");
      setDedicatoria("");
      setNotas(prefill.notas ?? "");
      setDescuento(0);
      setItems(prefill.items.map((it) => ({ ...it })));
    } else {
      setClienteId(null);
      setClienteNombre("");
      setClienteTelefono("");
      setEstado("cotizado");
      setFechaEntrega("");
      setHoraEntrega("");
      setTipoEntrega("recoge");
      setDireccionEntrega("");
      setTematica("");
      setDedicatoria("");
      setNotas("");
      setDescuento(0);
      setItems([]);
    }
  }, [open, initial, prefill]);

  useEffect(() => {
    return () => {
      if (imagePreview) URL.revokeObjectURL(imagePreview);
    };
  }, [imagePreview]);

  const selectedClient = useMemo(
    () => (clienteId ? clients.find((c) => c.id === clienteId) ?? null : null),
    [clienteId, clients],
  );

  const handleSelectClient = (id: number) => {
    if (!id) {
      setClienteId(null);
      return;
    }
    const found = clients.find((c) => c.id === id);
    if (!found) return;
    setClienteId(found.id);
    setClienteNombre(found.nombre);
    if (found.telefono) setClienteTelefono(found.telefono);
    if (found.direccion) setDireccionEntrega(found.direccion);
  };

  const totals = useMemo(
    () => computeOrderDraftTotals(items, descuento ?? 0),
    [items, descuento],
  );

  const addRecipeItem = async () => {
    const first = recipes[0];
    if (!first) return;
    const newItem: OrderItem = {
      tipo: "receta",
      receta_id: first.id,
      nombre: first.nombre,
      factor: 1,
      cantidad: first.rendimiento_base,
      unidad: first.unidad_rendimiento,
      costo_operativo_cop: 0,
      precio_unitario_cop: 0,
      subtotal_cop: 0,
      notas: "",
    };
    const nextIdx = items.length;
    setItems((prev) => [...prev, newItem]);
    try {
      const calc = await costingApi.calculateRecipe(first.id, { factor: 1 });
      const price =
        calc.precio_fijado_eval?.precio_fijado ?? calc.precio_sugerido;
      setItems((prev) =>
        prev.map((row, i) =>
          i === nextIdx
            ? {
                ...row,
                costo_operativo_cop: calc.costo_operativo_total,
                subtotal_cop: price,
                precio_unitario_cop:
                  calc.rendimiento_esperado > 0
                    ? Math.round(price / calc.rendimiento_esperado)
                    : price,
              }
            : row,
        ),
      );
    } catch {
      // Si falla el precálculo, la usuaria igual puede digitar el precio manualmente.
    }
  };

  const addFreeItem = () => {
    setItems((prev) => [
      ...prev,
      {
        tipo: "libre",
        nombre: "",
        factor: 1,
        cantidad: 1,
        unidad: "ud",
        costo_operativo_cop: 0,
        precio_unitario_cop: 0,
        subtotal_cop: 0,
        notas: "",
      },
    ]);
  };

  const updateItem = (idx: number, patch: Partial<OrderItem>) => {
    setItems((prev) =>
      prev.map((row, i) => (i === idx ? { ...row, ...patch } : row)),
    );
  };

  const handleRecipeSelect = async (idx: number, recipeId: number) => {
    const rec = recipes.find((r) => r.id === recipeId);
    if (!rec) return;
    updateItem(idx, {
      receta_id: rec.id,
      nombre: rec.nombre,
      cantidad: rec.rendimiento_base,
      unidad: rec.unidad_rendimiento,
      factor: 1,
    });
    try {
      const calc = await costingApi.calculateRecipe(rec.id, { factor: 1 });
      const price =
        calc.precio_fijado_eval?.precio_fijado ?? calc.precio_sugerido;
      updateItem(idx, {
        costo_operativo_cop: calc.costo_operativo_total,
        subtotal_cop: price,
        precio_unitario_cop:
          calc.rendimiento_esperado > 0
            ? Math.round(price / calc.rendimiento_esperado)
            : price,
      });
    } catch {
      // ignore
    }
  };

  const handleRecipeQtyChange = async (idx: number, qty: number) => {
    const row = items[idx];
    const rec = recipes.find((r) => r.id === row?.receta_id);
    if (!rec || qty <= 0) {
      updateItem(idx, { cantidad: qty });
      return;
    }
    const factor = Math.round((qty / rec.rendimiento_base) * 100) / 100;
    updateItem(idx, { cantidad: qty, factor });
    try {
      const calc = await costingApi.calculateRecipe(rec.id, {
        target_yield: qty,
      });
      const price =
        calc.precio_fijado_eval?.precio_fijado ?? calc.precio_sugerido;
      updateItem(idx, {
        factor: calc.factor,
        costo_operativo_cop: calc.costo_operativo_total,
        subtotal_cop: price,
        precio_unitario_cop:
          calc.rendimiento_esperado > 0
            ? Math.round(price / calc.rendimiento_esperado)
            : price,
      });
    } catch {
      // ignore
    }
  };

  const removeItem = (idx: number) => {
    setItems((prev) => prev.filter((_, i) => i !== idx));
  };

  const handlePickImage = (file: File | null | undefined) => {
    if (!file) return;
    if (!["image/jpeg", "image/png", "image/webp"].includes(file.type)) {
      setError("Usa una imagen JPG, PNG o WebP.");
      return;
    }
    setRawImage(file);
    setCropOpen(true);
    if (fileRef.current) fileRef.current.value = "";
  };

  const activePhotoSrc =
    imagePreview ??
    (!removeImage && initial?.imagen_referencia_url
      ? mediaUrl(initial.imagen_referencia_url)
      : null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    if (!clienteNombre.trim()) {
      setError("El nombre del cliente es obligatorio.");
      return;
    }
    if (items.length === 0) {
      setError("Agrega al menos un producto o ítem al pedido.");
      return;
    }
    if (items.some((it) => !it.nombre.trim())) {
      setError("Todos los ítems deben tener nombre.");
      return;
    }

    setSaving(true);
    try {
      await onSave(
        {
          cliente_id: clienteId,
          clear_cliente_id: Boolean(initial?.cliente_id && !clienteId),
          cliente_nombre: clienteNombre.trim(),
          cliente_telefono: clienteTelefono.trim(),
          estado,
          fecha_entrega: fechaEntrega,
          hora_entrega: horaEntrega,
          tipo_entrega: tipoEntrega,
          direccion_entrega:
            tipoEntrega === "domicilio" ? direccionEntrega.trim() : "",
          tematica: tematica.trim(),
          dedicatoria: dedicatoria.trim(),
          notas: notas.trim(),
          descuento_cop: descuento ?? 0,
          items,
        },
        { upload: imageFile, remove: removeImage },
      );
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error guardando pedido");
    } finally {
      setSaving(false);
    }
  };

  return (
    <>
      <Modal
        open={open}
        title={initial ? `Editar pedido ${initial.codigo}` : "Nuevo pedido"}
        subtitle="Registra cliente, entrega, productos en COP y referencia del diseño"
        onClose={onClose}
        size="lg"
      >
        <form onSubmit={handleSubmit} className="space-y-5">
          {error && <Alert kind="danger">{error}</Alert>}

          {/* Selector de cliente registrado + alerta automática de alergias */}
          {clients.length > 0 && (
            <div className="space-y-2.5">
              <Field
                label="Cliente registrado (opcional)"
                htmlFor="ord-cli-select"
                hint="Al elegir un cliente se completan sus datos y se muestran sus alergias o gustos"
              >
                <Select
                  id="ord-cli-select"
                  value={clienteId ?? 0}
                  onChange={(e) => handleSelectClient(Number(e.target.value))}
                >
                  <option value={0}>— Cliente nuevo / sin vincular —</option>
                  {clients.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.nombre}
                      {c.alergias ? " (⚠ Alergias)" : ""}
                    </option>
                  ))}
                </Select>
              </Field>

              {selectedClient?.alergias && (
                <Alert kind="warning">
                  <div className="flex items-start gap-2">
                    <AlertTriangle className="w-4 h-4 shrink-0 mt-0.5" />
                    <span>
                      <strong>¡Atención alergias de {selectedClient.nombre}!</strong>{" "}
                      {selectedClient.alergias}
                    </span>
                  </div>
                </Alert>
              )}

              {selectedClient?.gustos && (
                <div className="px-3 py-2 rounded-control bg-surface-subtle border border-border flex items-center gap-2 text-caption text-txt-muted">
                  <Heart className="w-3.5 h-3.5 text-brand-600 shrink-0" />
                  <span>
                    <strong className="text-txt-main">Gustos favoritos:</strong>{" "}
                    {selectedClient.gustos}
                  </span>
                </div>
              )}
            </div>
          )}

          {/* Cliente y entrega */}
          <div className="grid grid-cols-1 sm:grid-cols-12 gap-3">
            <Field label="Cliente" htmlFor="ord-cli" className="sm:col-span-5">
              <Input
                id="ord-cli"
                required
                value={clienteNombre}
                onChange={(e) => setClienteNombre(e.target.value)}
                placeholder="Ej. Laura Gómez"
              />
            </Field>
            <Field label="WhatsApp / Teléfono" htmlFor="ord-tel" className="sm:col-span-4">
              <Input
                id="ord-tel"
                value={clienteTelefono}
                onChange={(e) => setClienteTelefono(e.target.value)}
                placeholder="Ej. 300 123 4567"
              />
            </Field>
            <Field label="Estado" htmlFor="ord-est" className="sm:col-span-3">
              <Select
                id="ord-est"
                value={estado}
                onChange={(e) => setEstado(e.target.value as OrderStatus)}
              >
                <option value="cotizado">Cotizado</option>
                <option value="confirmado">Confirmado</option>
                <option value="en_produccion">En producción</option>
                <option value="listo">Listo</option>
                <option value="entregado">Entregado</option>
                <option value="cancelado">Cancelado</option>
              </Select>
            </Field>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end">
            <Field label="Fecha de entrega" htmlFor="ord-fecha" className="sm:col-span-4">
              <Input
                id="ord-fecha"
                type="date"
                value={fechaEntrega}
                onChange={(e) => setFechaEntrega(e.target.value)}
              />
            </Field>
            <Field label="Hora" htmlFor="ord-hora" className="sm:col-span-3">
              <Input
                id="ord-hora"
                type="time"
                value={horaEntrega}
                onChange={(e) => setHoraEntrega(e.target.value)}
              />
            </Field>
            <Field label="Entrega" className="sm:col-span-5">
              <SegmentedControl<DeliveryType>
                aria-label="Tipo de entrega"
                value={tipoEntrega}
                onChange={setTipoEntrega}
                options={[
                  { value: "recoge", label: "Recoge en punto" },
                  { value: "domicilio", label: "Domicilio" },
                ]}
              />
            </Field>
          </div>

          {tipoEntrega === "domicilio" && (
            <Field label="Dirección de entrega" htmlFor="ord-dir">
              <Input
                id="ord-dir"
                value={direccionEntrega}
                onChange={(e) => setDireccionEntrega(e.target.value)}
                placeholder="Calle, barrio, torre/apto..."
              />
            </Field>
          )}

          {/* Temática, dedicatoria y foto de referencia */}
          <div className="grid grid-cols-1 sm:grid-cols-12 gap-3">
            <div className="sm:col-span-8 space-y-3">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <Field label="Temática / diseño" htmlFor="ord-tem">
                  <Input
                    id="ord-tem"
                    value={tematica}
                    onChange={(e) => setTematica(e.target.value)}
                    placeholder="Ej. Flores vintage lavanda"
                  />
                </Field>
                <Field label="Dedicatoria" htmlFor="ord-ded">
                  <Input
                    id="ord-ded"
                    value={dedicatoria}
                    onChange={(e) => setDedicatoria(e.target.value)}
                    placeholder="Ej. Feliz Cumpleaños Mamá"
                  />
                </Field>
              </div>
              <Field label="Notas del pedido" htmlFor="ord-notas">
                <Textarea
                  id="ord-notas"
                  rows={2}
                  value={notas}
                  onChange={(e) => setNotas(e.target.value)}
                  placeholder="Alergias, sabor de relleno, empaque especial..."
                />
              </Field>
            </div>

            <div className="sm:col-span-4 space-y-1.5">
              <span className="block text-small font-medium text-txt-main">
                Foto de referencia
              </span>
              <input
                ref={fileRef}
                type="file"
                accept="image/jpeg,image/png,image/webp"
                className="hidden"
                onChange={(e) => handlePickImage(e.target.files?.[0])}
              />
              {activePhotoSrc ? (
                <div className="relative h-32 w-full rounded-control overflow-hidden border border-brand-light bg-surface-subtle">
                  <img
                    src={activePhotoSrc}
                    alt="Referencia del pedido"
                    className="w-full h-full object-cover"
                  />
                  <div className="absolute bottom-1.5 right-1.5 flex gap-1">
                    <Button
                      size="sm"
                      variant="secondary"
                      icon={<Upload className="w-3.5 h-3.5" />}
                      onClick={() => fileRef.current?.click()}
                    >
                      Cambiar
                    </Button>
                    <IconButton
                      size="sm"
                      variant="danger"
                      aria-label="Quitar foto de referencia"
                      onClick={() => {
                        setImageFile(null);
                        setImagePreview(null);
                        setRemoveImage(true);
                      }}
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </IconButton>
                  </div>
                </div>
              ) : (
                <button
                  type="button"
                  onClick={() => fileRef.current?.click()}
                  className="flex h-32 w-full flex-col items-center justify-center gap-1 rounded-control border border-dashed border-brand-medium bg-surface-subtle/60 hover:bg-brand-50 text-txt-muted transition-colors cursor-pointer px-3 text-center"
                >
                  <ImagePlus className="w-5 h-5 text-brand-500" aria-hidden />
                  <span className="text-caption font-medium text-txt-main">
                    Subir referencia
                  </span>
                </button>
              )}
            </div>
          </div>

          {/* Productos / ítems del pedido */}
          <div className="rounded-card border border-brand-light bg-surface-subtle/50 p-4 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h4 className="font-heading text-h3 text-txt-main">
                Productos y extras del pedido
              </h4>
              <div className="flex flex-wrap gap-2">
                <Button
                  size="sm"
                  variant="mint"
                  icon={<Plus className="w-3.5 h-3.5" />}
                  disabled={recipes.length === 0}
                  onClick={addRecipeItem}
                >
                  Agregar receta
                </Button>
                <Button
                  size="sm"
                  variant="secondary"
                  icon={<Sparkles className="w-3.5 h-3.5" />}
                  onClick={addFreeItem}
                >
                  Agregar ítem libre
                </Button>
              </div>
            </div>

            {items.length === 0 ? (
              <p className="text-caption text-txt-muted">
                Agrega una o varias recetas (calcula costo y precio sugerido en COP) o ítems libres como domicilio o topper.
              </p>
            ) : (
              <div className="space-y-2.5">
                {items.map((it, idx) => (
                  <div
                    key={idx}
                    className="rounded-control border border-brand-light bg-surface p-3 space-y-2"
                  >
                    <div className="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center">
                      <div className="sm:col-span-5">
                        {it.tipo === "receta" ? (
                          <Select
                            aria-label="Receta del pedido"
                            value={it.receta_id ?? ""}
                            onChange={(e) =>
                              handleRecipeSelect(idx, Number(e.target.value))
                            }
                          >
                            {recipes.map((r) => (
                              <option key={r.id} value={r.id}>
                                {r.nombre} (base {r.rendimiento_base}{" "}
                                {r.unidad_rendimiento})
                              </option>
                            ))}
                          </Select>
                        ) : (
                          <Input
                            aria-label="Nombre del ítem libre"
                            placeholder="Ej. Topper personalizado, Domicilio..."
                            value={it.nombre}
                            onChange={(e) =>
                              updateItem(idx, { nombre: e.target.value })
                            }
                          />
                        )}
                      </div>

                      <div className="sm:col-span-2">
                        <NumberInput
                          aria-label="Cantidad"
                          value={it.cantidad}
                          onValueChange={(v) => {
                            const qty = v ?? 1;
                            if (it.tipo === "receta") {
                              handleRecipeQtyChange(idx, qty);
                            } else {
                              updateItem(idx, { cantidad: qty });
                            }
                          }}
                          placeholder="Cant."
                        />
                      </div>

                      <div className="sm:col-span-2">
                        <NumberInput
                          aria-label="Costo estimado COP"
                          value={it.costo_operativo_cop}
                          onValueChange={(v) =>
                            updateItem(idx, { costo_operativo_cop: v ?? 0 })
                          }
                          placeholder="Costo COP"
                        />
                      </div>

                      <div className="sm:col-span-2">
                        <NumberInput
                          aria-label="Precio cobrado COP"
                          value={it.subtotal_cop}
                          onValueChange={(v) =>
                            updateItem(idx, { subtotal_cop: v ?? 0 })
                          }
                          placeholder="Precio COP"
                        />
                      </div>

                      <div className="sm:col-span-1 flex justify-end">
                        <IconButton
                          size="sm"
                          variant="danger"
                          aria-label="Quitar ítem"
                          onClick={() => removeItem(idx)}
                        >
                          <Trash2 className="w-4 h-4" />
                        </IconButton>
                      </div>
                    </div>

                    <div className="flex flex-wrap items-center gap-2 text-caption text-txt-muted">
                      <Badge
                        size="sm"
                        variant={it.tipo === "receta" ? "mint" : "berry"}
                      >
                        {it.tipo === "receta"
                          ? `Receta · ${it.cantidad} ${it.unidad}`
                          : "Ítem libre"}
                      </Badge>
                      <span>Costo: {formatCOP(it.costo_operativo_cop)}</span>
                      <span>·</span>
                      <span className="font-semibold text-brand-700">
                        Cobro: {formatCOP(it.subtotal_cop)}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            )}

            {/* Totales del pedido */}
            <div className="grid grid-cols-1 sm:grid-cols-12 gap-3 pt-3 border-t border-brand-light items-end">
              <Field
                label="Descuento (COP)"
                htmlFor="ord-desc"
                className="sm:col-span-4"
              >
                <NumberInput
                  id="ord-desc"
                  value={descuento}
                  onValueChange={setDescuento}
                  placeholder="0"
                />
              </Field>
              <div className="sm:col-span-8 flex flex-wrap items-center justify-end gap-4 text-small">
                <div>
                  <span className="text-caption text-txt-muted block">
                    Total pedido
                  </span>
                  <span className="font-heading text-h2 font-mono tabular-nums text-brand-700">
                    {formatCOP(totals.total)}
                  </span>
                </div>
                <div>
                  <span className="text-caption text-txt-muted block">
                    Ganancia estimada
                  </span>
                  <span className="font-heading text-h2 font-mono tabular-nums text-success">
                    {formatCOP(totals.ganancia)} ({formatPct(totals.margenPct)})
                  </span>
                </div>
              </div>
            </div>
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <Button variant="secondary" onClick={onClose}>
              Cancelar
            </Button>
            <Button type="submit" loading={saving}>
              {initial ? "Guardar cambios" : "Crear pedido"}
            </Button>
          </div>
        </form>
      </Modal>

      <ImageCropModal
        open={cropOpen}
        file={rawImage}
        defaultPreset="4:3"
        title="Recortar foto de referencia"
        onCancel={() => setCropOpen(false)}
        onConfirm={(cropped) => {
          if (imagePreview) URL.revokeObjectURL(imagePreview);
          setImageFile(cropped);
          setImagePreview(URL.createObjectURL(cropped));
          setRemoveImage(false);
          setCropOpen(false);
        }}
      />
    </>
  );
}
