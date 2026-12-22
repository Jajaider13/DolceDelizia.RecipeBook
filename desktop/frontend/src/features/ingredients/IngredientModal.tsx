import { useEffect, useState } from "react";
import type { BaseUnit, Ingredient } from "./types";
import { Alert, Button, Field, Input, Modal, Select } from "../../components";

interface Props {
  open: boolean;
  initial?: Ingredient | null;
  onClose: () => void;
  onSave: (data: { nombre: string; unidad_base: BaseUnit }) => Promise<void>;
}

export function IngredientModal({ open, initial, onClose, onSave }: Props) {
  const [nombre, setNombre] = useState("");
  const [unidadBase, setUnidadBase] = useState<BaseUnit>("g");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (open) {
      setNombre(initial?.nombre ?? "");
      setUnidadBase(initial?.unidad_base ?? "g");
      setError(null);
    }
  }, [open, initial]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      await onSave({ nombre: nombre.trim(), unidad_base: unidadBase });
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
      subtitle="Se usará como unidad base al escalar recetas"
      onClose={onClose}
      size="md"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <Field label="Nombre" htmlFor="ing-nombre">
          <Input
            id="ing-nombre"
            type="text"
            required
            value={nombre}
            onChange={(e) => setNombre(e.target.value)}
            placeholder="Ej. Harina de fuerza"
          />
        </Field>

        <Field label="Unidad base" htmlFor="ing-unidad">
          <Select
            id="ing-unidad"
            value={unidadBase}
            onChange={(e) => setUnidadBase(e.target.value as BaseUnit)}
          >
            <option value="g">Gramos (g)</option>
            <option value="ml">Mililitros (ml)</option>
            <option value="ud">Unidades (ud)</option>
          </Select>
        </Field>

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
