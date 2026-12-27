import { useEffect, useMemo, useState } from "react";
import type {
  BaseUnit,
  CreateIngredientInput,
  Ingredient,
  IngredientType,
} from "./types";
import { formatUnitCOP } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  Field,
  Input,
  Modal,
  NumberInput,
  SegmentedControl,
  Select,
} from "../../components";

interface Props {
  open: boolean;
  initial?: Ingredient | null;
  onClose: () => void;
  onSave: (data: CreateIngredientInput) => Promise<void>;
}

const purchaseUnitsByBase: Record<BaseUnit, { value: string; label: string; factor: number }[]> = {
  g: [
    { value: "g", label: "Gramos (g)", factor: 1 },
    { value: "kg", label: "Kilogramos (kg)", factor: 1000 },
  ],
  ml: [
    { value: "ml", label: "Mililitros (ml)", factor: 1 },
    { value: "l", label: "Litros (l)", factor: 1000 },
  ],
  ud: [{ value: "ud", label: "Unidades (ud)", factor: 1 }],
};

export function IngredientModal({ open, initial, onClose, onSave }: Props) {
  const [nombre, setNombre] = useState("");
  const [unidadBase, setUnidadBase] = useState<BaseUnit>("g");
  const [tipo, setTipo] = useState<IngredientType>("materia_prima");
  const [pricingMode, setPricingMode] = useState<"exact" | "estimated">("exact");

  const [precioCompra, setPrecioCompra] = useState<number | undefined>(undefined);
  const [cantidadCompra, setCantidadCompra] = useState<number | undefined>(undefined);
  const [unidadCompra, setUnidadCompra] = useState<string>("g");
  const [mermaPct, setMermaPct] = useState<number | undefined>(0);
  const [costoEstimado, setCostoEstimado] = useState<number | undefined>(undefined);
  const [proveedor, setProveedor] = useState("");
  const [precioNotas, setPrecioNotas] = useState("");

  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (open) {
      const base = initial?.unidad_base ?? "g";
      setNombre(initial?.nombre ?? "");
      setUnidadBase(base);
      setTipo(initial?.tipo ?? "materia_prima");
      const isEst = Boolean(initial?.precio_es_estimado && !(initial?.precio_compra > 0));
      setPricingMode(isEst ? "estimated" : "exact");
      setPrecioCompra(initial && initial.precio_compra > 0 ? initial.precio_compra : undefined);
      setCantidadCompra(initial && initial.cantidad_compra > 0 ? initial.cantidad_compra : undefined);
      setUnidadCompra(initial?.unidad_compra || base);
      setMermaPct(initial?.merma_pct ?? 0);
      setCostoEstimado(
        initial && initial.costo_unitario_estimado > 0
          ? initial.costo_unitario_estimado
          : undefined,
      );
      setProveedor(initial?.proveedor ?? "");
      setPrecioNotas("");
      setError(null);
    }
  }, [open, initial]);

  const compatibleUnits = purchaseUnitsByBase[unidadBase] ?? purchaseUnitsByBase.g;

  const handleBaseUnitChange = (nextBase: BaseUnit) => {
    setUnidadBase(nextBase);
    const valid = purchaseUnitsByBase[nextBase];
    if (!valid.some((u) => u.value === unidadCompra)) {
      setUnidadCompra(nextBase);
    }
  };

  const liveUnitCost = useMemo(() => {
    if (pricingMode === "estimated") {
      return costoEstimado && costoEstimado > 0 ? costoEstimado : 0;
    }
    if (!precioCompra || !cantidadCompra || precioCompra <= 0 || cantidadCompra <= 0) {
      return 0;
    }
    const unitMeta = compatibleUnits.find((u) => u.value === unidadCompra) ?? compatibleUnits[0];
    const qtyBase = cantidadCompra * unitMeta.factor;
    const m = mermaPct ?? 0;
    if (m < 0 || m >= 100 || qtyBase <= 0) return 0;
    return precioCompra / (qtyBase * (1 - m / 100));
  }, [pricingMode, costoEstimado, precioCompra, cantidadCompra, unidadCompra, compatibleUnits, mermaPct]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      const payload: CreateIngredientInput = {
        nombre: nombre.trim(),
        unidad_base: unidadBase,
        tipo,
        proveedor: proveedor.trim(),
        precio_notas: precioNotas.trim(),
        ...(pricingMode === "exact"
          ? {
              precio_compra: precioCompra ?? 0,
              cantidad_compra: cantidadCompra ?? 0,
              unidad_compra: unidadCompra || unidadBase,
              merma_pct: mermaPct ?? 0,
              costo_unitario_estimado: 0,
            }
          : {
              precio_compra: 0,
              cantidad_compra: 0,
              unidad_compra: "",
              merma_pct: 0,
              costo_unitario_estimado: costoEstimado ?? 0,
            }),
      };
      await onSave(payload);
      onClose();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error guardando ingrediente",
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal
      open={open}
      title={initial ? "Editar ingrediente" : "Nuevo ingrediente"}
      subtitle="Define unidad base y precio en COP por presentación o costo estimado"
      onClose={onClose}
      size="lg"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <div className="grid grid-cols-1 sm:grid-cols-12 gap-3">
          <Field label="Nombre" htmlFor="ing-nombre" className="sm:col-span-6">
            <Input
              id="ing-nombre"
              type="text"
              required
              value={nombre}
              onChange={(e) => setNombre(e.target.value)}
              placeholder="Ej. Mantequilla sin sal"
            />
          </Field>

          <Field label="Unidad base" htmlFor="ing-unidad" className="sm:col-span-3">
            <Select
              id="ing-unidad"
              value={unidadBase}
              onChange={(e) => handleBaseUnitChange(e.target.value as BaseUnit)}
            >
              <option value="g">Gramos (g)</option>
              <option value="ml">Mililitros (ml)</option>
              <option value="ud">Unidades (ud)</option>
            </Select>
          </Field>

          <Field label="Tipo" htmlFor="ing-tipo" className="sm:col-span-3">
            <Select
              id="ing-tipo"
              value={tipo}
              onChange={(e) => setTipo(e.target.value as IngredientType)}
            >
              <option value="materia_prima">Materia prima</option>
              <option value="empaque">Empaque</option>
            </Select>
          </Field>
        </div>

        <div className="rounded-card border border-brand-light bg-surface-subtle/60 p-4 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="text-small font-medium text-txt-main">
              Precio en COP (opcional)
            </span>
            <SegmentedControl<"exact" | "estimated">
              aria-label="Modo de precio del ingrediente"
              value={pricingMode}
              onChange={setPricingMode}
              options={[
                { value: "exact", label: "Por presentación de compra" },
                { value: "estimated", label: "Costo estimado rápido" },
              ]}
            />
          </div>

          {pricingMode === "exact" ? (
            <div className="grid grid-cols-1 sm:grid-cols-12 gap-3">
              <Field
                label="Precio del paquete (COP)"
                htmlFor="ing-precio"
                className="sm:col-span-4"
              >
                <NumberInput
                  id="ing-precio"
                  value={precioCompra}
                  onValueChange={setPrecioCompra}
                  placeholder="Ej. 18000"
                />
              </Field>
              <Field
                label="Cantidad comprada"
                htmlFor="ing-cant-compra"
                className="sm:col-span-3"
              >
                <NumberInput
                  id="ing-cant-compra"
                  value={cantidadCompra}
                  onValueChange={setCantidadCompra}
                  placeholder="Ej. 500"
                />
              </Field>
              <Field
                label="Unidad compra"
                htmlFor="ing-uni-compra"
                className="sm:col-span-3"
              >
                <Select
                  id="ing-uni-compra"
                  value={unidadCompra}
                  onChange={(e) => setUnidadCompra(e.target.value)}
                >
                  {compatibleUnits.map((u) => (
                    <option key={u.value} value={u.value}>
                      {u.label}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field
                label="Merma (%)"
                htmlFor="ing-merma"
                className="sm:col-span-2"
              >
                <NumberInput
                  id="ing-merma"
                  value={mermaPct}
                  onValueChange={setMermaPct}
                  placeholder="0"
                />
              </Field>
            </div>
          ) : (
            <Field
              label={`Costo estimado por 1 ${unidadBase} (COP)`}
              htmlFor="ing-est"
              hint="Úsalo cuando quieras estimar rápido sin ingresar presentación exacta"
            >
              <NumberInput
                id="ing-est"
                value={costoEstimado}
                onValueChange={setCostoEstimado}
                placeholder="Ej. 40"
              />
            </Field>
          )}

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <Field label="Proveedor (opcional)" htmlFor="ing-prov">
              <Input
                id="ing-prov"
                type="text"
                value={proveedor}
                onChange={(e) => setProveedor(e.target.value)}
                placeholder="Ej. Distribuidora Central"
              />
            </Field>
            <Field label="Nota de precio (historial)" htmlFor="ing-nota">
              <Input
                id="ing-nota"
                type="text"
                value={precioNotas}
                onChange={(e) => setPrecioNotas(e.target.value)}
                placeholder="Ej. Subió este mes / oferta"
              />
            </Field>
          </div>

          <div className="flex items-center justify-between rounded-control bg-surface border border-brand-light px-3.5 py-2.5">
            <span className="text-caption text-txt-muted">
              Costo unitario calculado
            </span>
            <div className="flex items-center gap-2">
              {pricingMode === "estimated" && liveUnitCost > 0 && (
                <Badge size="sm" variant="accent">
                  Estimado
                </Badge>
              )}
              <span className="font-mono font-semibold text-small text-brand-700 tabular-nums">
                {liveUnitCost > 0
                  ? formatUnitCOP(liveUnitCost, unidadBase)
                  : "Sin precio"}
              </span>
            </div>
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-2">
          <Button variant="secondary" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" loading={saving}>
            Guardar
          </Button>
        </div>
      </form>
    </Modal>
  );
}
