import { useEffect, useState } from "react";
import type { PurchaseInput, ShoppingItem } from "./types";
import { formatCOP } from "../../lib/currency";
import {
  Alert,
  Button,
  Field,
  Input,
  Modal,
  NumberInput,
} from "../../components";

interface Props {
  item: ShoppingItem | null;
  onClose: () => void;
  onConfirm: (payload: PurchaseInput) => Promise<void>;
}

export function PurchaseConfirmModal({ item, onClose, onConfirm }: Props) {
  const [cantidad, setCantidad] = useState<number | undefined>(0);
  const [unidad, setUnidad] = useState("g");
  const [paquetes, setPaquetes] = useState<number | undefined>(undefined);
  const [precioTotal, setPrecioTotal] = useState<number | undefined>(undefined);
  const [proveedor, setProveedor] = useState("");
  const [notas, setNotas] = useState("");
  const [actualizarPrecio, setActualizarPrecio] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!item) return;
    setError(null);
    if (
      item.tiene_presentacion &&
      item.cantidad_sugerida_compra &&
      item.unidad_compra
    ) {
      setCantidad(item.cantidad_sugerida_compra);
      setUnidad(item.unidad_compra);
      setPaquetes(item.paquetes_sugeridos);
    } else {
      setCantidad(item.faltante);
      setUnidad(item.unidad_base);
      setPaquetes(undefined);
    }
    setPrecioTotal(
      item.costo_estimado_cop > 0 ? item.costo_estimado_cop : undefined,
    );
    setProveedor(item.proveedor ?? "");
    setNotas("");
    setActualizarPrecio(false);
  }, [item]);

  if (!item) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!cantidad || cantidad <= 0) {
      setError("La cantidad comprada debe ser mayor a 0.");
      return;
    }
    setError(null);
    setSaving(true);
    try {
      await onConfirm({
        ingrediente_id: item.ingrediente_id,
        pantry_item_id: item.pantry_item_id,
        nombre: item.nombre,
        cantidad_comprada: cantidad,
        unidad: unidad.trim() || item.unidad_base,
        precio_total_cop:
          precioTotal && precioTotal > 0 ? precioTotal : undefined,
        actualizar_precio: Boolean(
          actualizarPrecio && item.ingrediente_id && precioTotal && precioTotal > 0,
        ),
        paquetes_comprados:
          paquetes && paquetes > 0 ? paquetes : undefined,
        proveedor: proveedor.trim(),
        notas: notas.trim(),
      });
      onClose();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo registrar la compra",
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal
      open={Boolean(item)}
      title={`Registrar compra · ${item.nombre}`}
      subtitle="Se sumará automáticamente al stock de Mi Despensa"
      onClose={onClose}
      size="md"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <div className="rounded-control bg-surface-subtle border border-brand-light p-3 text-caption text-txt-muted">
          Faltante exacto:{" "}
          <strong className="font-mono text-txt-main">
            {item.faltante} {item.unidad_base}
          </strong>
          {item.tiene_presentacion && item.paquetes_sugeridos ? (
            <>
              {" "}
              · Sugerido:{" "}
              <strong className="font-mono text-brand-700">
                {item.paquetes_sugeridos} × {item.cantidad_compra_unit}{" "}
                {item.unidad_compra} ({formatCOP(item.costo_estimado_cop)})
              </strong>
            </>
          ) : null}
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-12 gap-3">
          <Field
            label="Cantidad comprada"
            htmlFor="pur-cant"
            className="sm:col-span-5"
          >
            <NumberInput
              id="pur-cant"
              value={cantidad}
              onValueChange={setCantidad}
              placeholder="0"
            />
          </Field>
          <Field label="Unidad" htmlFor="pur-uni" className="sm:col-span-3">
            <Input
              id="pur-uni"
              value={unidad}
              onChange={(e) => setUnidad(e.target.value)}
            />
          </Field>
          <Field
            label="Total pagado (COP)"
            htmlFor="pur-precio"
            className="sm:col-span-4"
          >
            <NumberInput
              id="pur-precio"
              value={precioTotal}
              onValueChange={setPrecioTotal}
              placeholder="Opcional"
            />
          </Field>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <Field label="Proveedor (opcional)" htmlFor="pur-prov">
            <Input
              id="pur-prov"
              value={proveedor}
              onChange={(e) => setProveedor(e.target.value)}
              placeholder="Ej. Distribuidora Central"
            />
          </Field>
          <Field label="Nota (opcional)" htmlFor="pur-nota">
            <Input
              id="pur-nota"
              value={notas}
              onChange={(e) => setNotas(e.target.value)}
              placeholder="Ej. Subió de precio / oferta"
            />
          </Field>
        </div>

        {item.ingrediente_id && (
          <label className="flex items-start gap-2 text-small text-txt-main cursor-pointer rounded-control border border-brand-light bg-surface-subtle/60 p-3">
            <input
              type="checkbox"
              checked={actualizarPrecio}
              onChange={(e) => setActualizarPrecio(e.target.checked)}
              className="accent-brand-600 mt-0.5"
            />
            <span>
              <strong>Actualizar precio en Ingredientes</strong>
              <span className="block text-caption text-txt-muted">
                Guarda el precio real pagado en el catálogo y registra el cambio en el historial de precios.
              </span>
            </span>
          </label>
        )}

        <div className="flex justify-end gap-2 pt-2">
          <Button variant="secondary" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" variant="success" loading={saving}>
            Confirmar compra
          </Button>
        </div>
      </form>
    </Modal>
  );
}
