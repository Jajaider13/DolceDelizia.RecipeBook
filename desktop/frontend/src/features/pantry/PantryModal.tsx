import { useEffect, useState } from "react";
import type { Ingredient } from "../ingredients/types";
import type {
  CreatePantryInput,
  PantryCategory,
  PantryItem,
  UpdatePantryInput,
} from "./types";
import {
  Alert,
  Button,
  Field,
  Input,
  Modal,
  NumberInput,
  Select,
  Textarea,
} from "../../components";

interface Props {
  open: boolean;
  initial: PantryItem | null;
  ingredients: Ingredient[];
  onClose: () => void;
  onSave: (input: CreatePantryInput | UpdatePantryInput) => Promise<void>;
}

const unitSuggestions = [
  "g",
  "kg",
  "ml",
  "l",
  "ud",
  "paquete",
  "lata",
  "frasco",
  "caja",
  "bolsa",
];

export function PantryModal({
  open,
  initial,
  ingredients,
  onClose,
  onSave,
}: Props) {
  const [ingredienteId, setIngredienteId] = useState<string>("");
  const [nombre, setNombre] = useState("");
  const [categoria, setCategoria] = useState<PantryCategory>("reposteria");
  const [cantidad, setCantidad] = useState<number | undefined>(1);
  const [unidad, setUnidad] = useState("ud");
  const [puntoReorden, setPuntoReorden] = useState<number | undefined>(0);
  const [notas, setNotas] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    if (initial) {
      setIngredienteId(initial.ingrediente_id ? String(initial.ingrediente_id) : "");
      setNombre(initial.nombre);
      setCategoria(initial.categoria);
      setCantidad(initial.cantidad);
      setUnidad(initial.unidad);
      setPuntoReorden(initial.punto_reorden);
      setNotas(initial.notas ?? "");
    } else {
      setIngredienteId("");
      setNombre("");
      setCategoria("reposteria");
      setCantidad(1);
      setUnidad("ud");
      setPuntoReorden(0);
      setNotas("");
    }
    setError(null);
  }, [open, initial]);

  const handleIngredientChange = (val: string) => {
    setIngredienteId(val);
    if (!val) return;
    const found = ingredients.find((i) => i.id === Number(val));
    if (found) {
      if (!nombre.trim() || !initial) {
        setNombre(found.nombre);
      }
      if (!initial) {
        setUnidad(found.unidad_base);
      }
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      const parsedIng = ingredienteId ? Number(ingredienteId) : undefined;
      const safeCantidad = cantidad ?? 0;
      const safeReorden = puntoReorden ?? 0;
      if (initial) {
        const payload: UpdatePantryInput = {
          nombre: nombre.trim(),
          categoria,
          cantidad: safeCantidad,
          unidad: unidad.trim() || "ud",
          punto_reorden: safeReorden,
          notas: notas.trim(),
        };
        if (parsedIng) {
          payload.ingrediente_id = parsedIng;
        } else if (initial.ingrediente_id) {
          payload.clear_ingrediente_id = true;
        }
        await onSave(payload);
      } else {
        const payload: CreatePantryInput = {
          ingrediente_id: parsedIng,
          nombre: nombre.trim(),
          categoria,
          cantidad: safeCantidad,
          unidad: unidad.trim() || "ud",
          punto_reorden: safeReorden,
          notas: notas.trim(),
        };
        await onSave(payload);
      }
      onClose();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error guardando item de despensa",
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal
      open={open}
      title={initial ? "Editar en despensa" : "Agregar a mi despensa"}
      subtitle="Controla tu stock disponible y umbral de reposición"
      onClose={onClose}
      size="md"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <Field
          label="Vincular a ingrediente del catálogo (opcional)"
          htmlFor="pantry-ing"
        >
          <Select
            id="pantry-ing"
            value={ingredienteId}
            onChange={(e) => handleIngredientChange(e.target.value)}
          >
            <option value="">Sin vincular (item libre)</option>
            {ingredients.map((ing) => (
              <option key={ing.id} value={ing.id}>
                {ing.nombre} ({ing.unidad_base})
              </option>
            ))}
          </Select>
        </Field>

        <Field label="Nombre" htmlFor="pantry-nombre">
          <Input
            id="pantry-nombre"
            type="text"
            required
            value={nombre}
            onChange={(e) => setNombre(e.target.value)}
            placeholder="Ej. Leche condensada, Galletas Oreo..."
          />
        </Field>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <Field label="Categoría" htmlFor="pantry-cat">
            <Select
              id="pantry-cat"
              value={categoria}
              onChange={(e) => setCategoria(e.target.value as PantryCategory)}
            >
              <option value="lacteos">Lácteos</option>
              <option value="reposteria">Repostería</option>
              <option value="frutas">Frutas</option>
              <option value="galletas">Galletas</option>
              <option value="otros">Otros</option>
            </Select>
          </Field>

          <Field label="Unidad" htmlFor="pantry-unit">
            <Input
              id="pantry-unit"
              list="pantry-unit-suggestions"
              type="text"
              required
              value={unidad}
              onChange={(e) => setUnidad(e.target.value)}
              placeholder="ud, paquete, g, ml..."
            />
            <datalist id="pantry-unit-suggestions">
              {unitSuggestions.map((u) => (
                <option key={u} value={u} />
              ))}
            </datalist>
          </Field>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <Field label="Cantidad actual" htmlFor="pantry-qty">
            <NumberInput
              id="pantry-qty"
              value={cantidad}
              onValueChange={setCantidad}
              placeholder="0"
            />
          </Field>

          <Field
            label="Avisar si baja de"
            htmlFor="pantry-reorder"
            hint="0 desactiva alerta"
          >
            <NumberInput
              id="pantry-reorder"
              value={puntoReorden}
              onValueChange={setPuntoReorden}
              placeholder="0"
            />
          </Field>
        </div>

        <Field label="Notas (opcional)" htmlFor="pantry-notas">
          <Textarea
            id="pantry-notas"
            rows={2}
            value={notas}
            onChange={(e) => setNotas(e.target.value)}
            placeholder="Marca preferida, fecha de vencimiento o ubicación..."
          />
        </Field>

        <div className="flex justify-end gap-2 pt-2">
          <Button variant="secondary" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" loading={saving}>
            {initial ? "Guardar cambios" : "Agregar"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
