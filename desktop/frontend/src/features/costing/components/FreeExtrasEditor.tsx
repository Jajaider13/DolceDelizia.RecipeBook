import { Plus, Trash2 } from "lucide-react";
import type { ExtraCostCategory, ExtraCostItem } from "../types";
import {
  Badge,
  Button,
  IconButton,
  Input,
  NumberInput,
  Select,
} from "../../../components";

interface Props {
  items: ExtraCostItem[];
  onChange: (next: ExtraCostItem[]) => void;
  title?: string;
  emptyText?: string;
  addLabel?: string;
}

const categoryLabels: Record<ExtraCostCategory, string> = {
  empaque: "Empaque",
  decoracion: "Decoración",
  domicilio: "Domicilio",
  otro: "Otro / libre",
};

export function FreeExtrasEditor({
  items,
  onChange,
  title,
  emptyText = "Sin costos adicionales o estimados.",
  addLabel = "Agregar costo libre",
}: Props) {
  const addRow = () => {
    onChange([
      ...items,
      {
        nombre: "",
        categoria: "otro",
        monto: 0,
        es_escalable: false,
        es_estimado: false,
        notas: "",
      },
    ]);
  };

  const updateRow = (index: number, patch: Partial<ExtraCostItem>) => {
    onChange(items.map((row, i) => (i === index ? { ...row, ...patch } : row)));
  };

  const removeRow = (index: number) => {
    onChange(items.filter((_, i) => i !== index));
  };

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between gap-2">
        {title && (
          <p className="text-small font-medium text-txt-main">{title}</p>
        )}
        <Button
          size="sm"
          variant="secondary"
          icon={<Plus className="w-3.5 h-3.5" />}
          onClick={addRow}
          className="ml-auto"
        >
          {addLabel}
        </Button>
      </div>

      {items.length === 0 ? (
        <p className="text-caption text-txt-muted">{emptyText}</p>
      ) : (
        <div className="space-y-2.5">
          {items.map((row, idx) => (
            <div
              key={idx}
              className="rounded-control border border-brand-light bg-surface-subtle/60 p-3 space-y-2.5"
            >
              <div className="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center">
                <div className="sm:col-span-5">
                  <Input
                    type="text"
                    aria-label="Concepto de costo"
                    placeholder="Ej. Caja con ventana, Topper, Domicilio..."
                    value={row.nombre}
                    onChange={(e) => updateRow(idx, { nombre: e.target.value })}
                  />
                </div>
                <div className="sm:col-span-3">
                  <Select
                    aria-label="Categoría"
                    value={row.categoria}
                    onChange={(e) =>
                      updateRow(idx, {
                        categoria: e.target.value as ExtraCostCategory,
                      })
                    }
                  >
                    {(Object.keys(categoryLabels) as ExtraCostCategory[]).map(
                      (cat) => (
                        <option key={cat} value={cat}>
                          {categoryLabels[cat]}
                        </option>
                      ),
                    )}
                  </Select>
                </div>
                <div className="sm:col-span-3">
                  <NumberInput
                    aria-label="Monto en COP"
                    placeholder="Monto COP"
                    value={row.monto || undefined}
                    onValueChange={(v) => updateRow(idx, { monto: v ?? 0 })}
                  />
                </div>
                <div className="sm:col-span-1 flex justify-end">
                  <IconButton
                    size="sm"
                    variant="danger"
                    aria-label="Eliminar costo extra"
                    onClick={() => removeRow(idx)}
                  >
                    <Trash2 className="w-4 h-4" />
                  </IconButton>
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-4 text-caption text-txt-muted">
                <label className="inline-flex items-center gap-1.5 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={row.es_escalable}
                    onChange={(e) =>
                      updateRow(idx, { es_escalable: e.target.checked })
                    }
                    className="accent-brand-600 rounded-badge"
                  />
                  <span>Escala con porciones/lote</span>
                </label>

                <label className="inline-flex items-center gap-1.5 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={row.es_estimado}
                    onChange={(e) =>
                      updateRow(idx, { es_estimado: e.target.checked })
                    }
                    className="accent-brand-600 rounded-badge"
                  />
                  <span>Es un estimado</span>
                </label>

                {row.es_estimado && (
                  <Badge size="sm" variant="accent">
                    Estimado
                  </Badge>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
