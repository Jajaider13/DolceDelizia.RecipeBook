import { useEffect, useState } from "react";
import type { Recipe } from "../recipes/types";
import type {
  CreateUpcomingInput,
  UpcomingCreation,
  UpcomingStatus,
  UpdateUpcomingInput,
} from "./types";
import {
  Alert,
  Button,
  Field,
  Input,
  Modal,
  Select,
  Textarea,
} from "../../components";

interface Props {
  open: boolean;
  initial: UpcomingCreation | null;
  defaultStatus?: UpcomingStatus;
  recipes: Recipe[];
  onClose: () => void;
  onSave: (input: CreateUpcomingInput | UpdateUpcomingInput) => Promise<void>;
}

export function UpcomingModal({
  open,
  initial,
  defaultStatus = "idea",
  recipes,
  onClose,
  onSave,
}: Props) {
  const [titulo, setTitulo] = useState("");
  const [descripcion, setDescripcion] = useState("");
  const [fechaObjetivo, setFechaObjetivo] = useState("");
  const [estado, setEstado] = useState<UpcomingStatus>("idea");
  const [recetaId, setRecetaId] = useState("");
  const [tagsRaw, setTagsRaw] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    if (initial) {
      setTitulo(initial.titulo);
      setDescripcion(initial.descripcion ?? "");
      setFechaObjetivo(initial.fecha_objetivo ?? "");
      setEstado(initial.estado);
      setRecetaId(initial.receta_id ? String(initial.receta_id) : "");
      setTagsRaw((initial.etiquetas ?? []).join(", "));
    } else {
      setTitulo("");
      setDescripcion("");
      setFechaObjetivo("");
      setEstado(defaultStatus);
      setRecetaId("");
      setTagsRaw("");
    }
    setError(null);
  }, [open, initial, defaultStatus]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      const parsedTags = tagsRaw
        .split(",")
        .map((t) => t.trim())
        .filter(Boolean);
      const parsedRec = recetaId ? Number(recetaId) : undefined;

      if (initial) {
        const payload: UpdateUpcomingInput = {
          titulo: titulo.trim(),
          descripcion: descripcion.trim(),
          fecha_objetivo: fechaObjetivo.trim(),
          estado,
          etiquetas: parsedTags,
        };
        if (parsedRec) {
          payload.receta_id = parsedRec;
        } else if (initial.receta_id) {
          payload.clear_receta_id = true;
        }
        await onSave(payload);
      } else {
        await onSave({
          titulo: titulo.trim(),
          descripcion: descripcion.trim(),
          fecha_objetivo: fechaObjetivo.trim(),
          estado,
          receta_id: parsedRec,
          etiquetas: parsedTags,
        });
      }
      onClose();
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Error guardando próxima creación",
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal
      open={open}
      title={initial ? "Editar creación" : "Nueva próxima creación"}
      subtitle="Planifica tus futuros postres, pedidos o pruebas"
      onClose={onClose}
      size="md"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <Field label="Título" htmlFor="up-title">
          <Input
            id="up-title"
            type="text"
            required
            value={titulo}
            onChange={(e) => setTitulo(e.target.value)}
            placeholder="Ej. Postres para Navidad, Brigadeiro Blanco..."
          />
        </Field>

        <Field label="Descripción (opcional)" htmlFor="up-desc">
          <Textarea
            id="up-desc"
            rows={3}
            value={descripcion}
            onChange={(e) => setDescripcion(e.target.value)}
            placeholder="Sabores, decoración, presentación o detalles del pedido..."
          />
        </Field>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <Field label="Fecha objetivo" htmlFor="up-date">
            <Input
              id="up-date"
              type="date"
              value={fechaObjetivo}
              onChange={(e) => setFechaObjetivo(e.target.value)}
            />
          </Field>

          <Field label="Estado" htmlFor="up-status">
            <Select
              id="up-status"
              value={estado}
              onChange={(e) => setEstado(e.target.value as UpcomingStatus)}
            >
              <option value="idea">Idea</option>
              <option value="planificado">Planificado</option>
              <option value="en_proceso">En proceso</option>
              <option value="completado">Completado</option>
            </Select>
          </Field>
        </div>

        <Field label="Receta asociada (opcional)" htmlFor="up-recipe">
          <Select
            id="up-recipe"
            value={recetaId}
            onChange={(e) => setRecetaId(e.target.value)}
          >
            <option value="">Sin receta asociada</option>
            {recipes.map((rec) => (
              <option key={rec.id} value={rec.id}>
                {rec.nombre}
              </option>
            ))}
          </Select>
        </Field>

        <Field
          label="Etiquetas (opcional)"
          htmlFor="up-tags"
          hint="Separadas por comas"
        >
          <Input
            id="up-tags"
            type="text"
            value={tagsRaw}
            onChange={(e) => setTagsRaw(e.target.value)}
            placeholder="Ej. navidad, chocolate, regalo"
          />
        </Field>

        <div className="flex justify-end gap-2 pt-2">
          <Button variant="secondary" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" loading={saving}>
            {initial ? "Guardar cambios" : "Agendar"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
