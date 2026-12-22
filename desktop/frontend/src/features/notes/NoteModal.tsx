import { useEffect, useState } from "react";
import { Pin } from "lucide-react";
import type { Recipe } from "../recipes/types";
import type { CreateNoteInput, Note, UpdateNoteInput } from "./types";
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
  initial: Note | null;
  recipes: Recipe[];
  onClose: () => void;
  onSave: (input: CreateNoteInput | UpdateNoteInput) => Promise<void>;
}

const presetTags = ["Truco", "Idea", "Ajuste", "Proveedor", "Horneado"];

export function NoteModal({ open, initial, recipes, onClose, onSave }: Props) {
  const [titulo, setTitulo] = useState("");
  const [contenido, setContenido] = useState("");
  const [etiqueta, setEtiqueta] = useState("");
  const [recetaId, setRecetaId] = useState("");
  const [fijada, setFijada] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    if (initial) {
      setTitulo(initial.titulo);
      setContenido(initial.contenido);
      setEtiqueta(initial.etiqueta ?? "");
      setRecetaId(initial.receta_id ? String(initial.receta_id) : "");
      setFijada(initial.fijada);
    } else {
      setTitulo("");
      setContenido("");
      setEtiqueta("");
      setRecetaId("");
      setFijada(false);
    }
    setError(null);
  }, [open, initial]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      const parsedRec = recetaId ? Number(recetaId) : undefined;
      if (initial) {
        const payload: UpdateNoteInput = {
          titulo: titulo.trim(),
          contenido: contenido.trim(),
          etiqueta: etiqueta.trim(),
          fijada,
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
          contenido: contenido.trim(),
          etiqueta: etiqueta.trim(),
          receta_id: parsedRec,
          fijada,
        });
      }
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error guardando nota");
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal
      open={open}
      title={initial ? "Editar nota" : "Nueva nota"}
      subtitle="Guarda ideas, trucos de horneado o recordatorios dulces"
      onClose={onClose}
      size="md"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        <Field label="Título" htmlFor="note-title">
          <Input
            id="note-title"
            type="text"
            required
            value={titulo}
            onChange={(e) => setTitulo(e.target.value)}
            placeholder="Ej. Temperatura ideal para merengue suizo"
          />
        </Field>

        <Field label="Contenido" htmlFor="note-content">
          <Textarea
            id="note-content"
            rows={5}
            value={contenido}
            onChange={(e) => setContenido(e.target.value)}
            placeholder="Escribe tus apuntes, pruebas o ajustes..."
          />
        </Field>

        <div className="space-y-2">
          <Field label="Etiqueta (opcional)" htmlFor="note-tag">
            <Input
              id="note-tag"
              type="text"
              value={etiqueta}
              onChange={(e) => setEtiqueta(e.target.value)}
              placeholder="Ej. Truco, Idea, Proveedor..."
            />
          </Field>
          <div className="flex flex-wrap gap-1.5">
            {presetTags.map((tag) => (
              <button
                key={tag}
                type="button"
                onClick={() => setEtiqueta(tag)}
                className={`rounded-pill px-2.5 py-1 text-caption transition-colors cursor-pointer border ${
                  etiqueta.toLowerCase() === tag.toLowerCase()
                    ? "bg-brand-100 text-brand-900 border-brand-300"
                    : "bg-surface-subtle text-txt-muted border-brand-light hover:text-txt-main"
                }`}
              >
                {tag}
              </button>
            ))}
          </div>
        </div>

        <Field label="Receta asociada (opcional)" htmlFor="note-recipe">
          <Select
            id="note-recipe"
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

        <label className="flex items-center gap-2.5 text-small text-txt-main cursor-pointer select-none">
          <input
            type="checkbox"
            checked={fijada}
            onChange={(e) => setFijada(e.target.checked)}
            className="w-4 h-4 accent-brand-500 rounded-badge"
          />
          <Pin className="w-4 h-4 text-accent-700" aria-hidden />
          Fijar esta nota arriba
        </label>

        <div className="flex justify-end gap-2 pt-2">
          <Button variant="secondary" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" loading={saving}>
            {initial ? "Guardar cambios" : "Crear nota"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
