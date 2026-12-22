import { useEffect, useRef, useState } from "react";
import { Crop, ImagePlus, Trash2, Upload } from "lucide-react";
import type { Recipe } from "../recipes/types";
import {
  Alert,
  Button,
  Field,
  IconButton,
  ImageCropModal,
  Input,
  Modal,
  Select,
  Textarea,
} from "../../components";

interface Props {
  open: boolean;
  recipes: Recipe[];
  onClose: () => void;
  onUpload: (
    file: File,
    meta: { titulo?: string; descripcion?: string; receta_id?: number },
  ) => Promise<void>;
}

export function PhotoUploadModal({ open, recipes, onClose, onUpload }: Props) {
  const [rawFile, setRawFile] = useState<File | null>(null);
  const [cropOpen, setCropOpen] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<string | null>(null);
  const [titulo, setTitulo] = useState("");
  const [descripcion, setDescripcion] = useState("");
  const [recetaId, setRecetaId] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!open) return;
    setRawFile(null);
    setCropOpen(false);
    setFile(null);
    setPreview((prev) => {
      if (prev) URL.revokeObjectURL(prev);
      return null;
    });
    setTitulo("");
    setDescripcion("");
    setRecetaId("");
    setError(null);
    if (fileRef.current) fileRef.current.value = "";
  }, [open]);

  useEffect(() => {
    return () => {
      if (preview) URL.revokeObjectURL(preview);
    };
  }, [preview]);

  const handlePick = (picked: File | null | undefined) => {
    if (!picked) return;
    if (picked.size > 25 * 1024 * 1024) {
      setError("La imagen supera el máximo de 25 MB.");
      return;
    }
    if (!["image/jpeg", "image/png", "image/webp"].includes(picked.type)) {
      setError("Formato no soportado. Usa JPG, PNG o WebP.");
      return;
    }
    setError(null);
    setRawFile(picked);
    setCropOpen(true);
    if (fileRef.current) fileRef.current.value = "";
  };

  const handleCropConfirm = (cropped: File) => {
    if (preview) URL.revokeObjectURL(preview);
    setFile(cropped);
    setPreview(URL.createObjectURL(cropped));
    if (!titulo.trim() && rawFile) {
      setTitulo(rawFile.name.replace(/\.[^.]+$/, ""));
    }
    setCropOpen(false);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!file) {
      setError("Selecciona una imagen para subir.");
      return;
    }
    setError(null);
    setSaving(true);
    try {
      await onUpload(file, {
        titulo: titulo.trim() || undefined,
        descripcion: descripcion.trim() || undefined,
        receta_id: recetaId ? Number(recetaId) : undefined,
      });
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error subiendo foto");
    } finally {
      setSaving(false);
    }
  };

  return (
    <>
      <Modal
        open={open && !cropOpen}
        title="Subir foto a mi galería"
        subtitle="Guarda tus creaciones terminadas, pruebas o inspiración"
        onClose={onClose}
        size="md"
      >
        <form onSubmit={handleSubmit} className="space-y-4">
          {error && <Alert kind="danger">{error}</Alert>}

          <input
            ref={fileRef}
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="hidden"
            onChange={(e) => handlePick(e.target.files?.[0])}
          />

          {preview ? (
            <div className="relative h-52 w-full overflow-hidden rounded-card border border-brand-light bg-surface-subtle flex items-center justify-center">
              <img
                src={preview}
                alt="Vista previa"
                className="w-full h-full object-contain"
              />
              <div className="absolute bottom-2 right-2 flex items-center gap-1.5">
                {rawFile && (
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
                  onClick={() => fileRef.current?.click()}
                >
                  Cambiar
                </Button>
                <IconButton
                  size="sm"
                  variant="danger"
                  aria-label="Quitar imagen seleccionada"
                  onClick={() => {
                    if (preview) URL.revokeObjectURL(preview);
                    setPreview(null);
                    setFile(null);
                    setRawFile(null);
                    if (fileRef.current) fileRef.current.value = "";
                  }}
                  className="bg-surface/90"
                >
                  <Trash2 className="w-4 h-4" />
                </IconButton>
              </div>
            </div>
          ) : (
            <button
              type="button"
              onClick={() => fileRef.current?.click()}
              onDragOver={(e) => e.preventDefault()}
              onDrop={(e) => {
                e.preventDefault();
                handlePick(e.dataTransfer.files?.[0]);
              }}
              className="flex h-52 flex-col items-center justify-center gap-1.5 w-full rounded-card border border-dashed border-brand-medium bg-surface-subtle/60 hover:bg-brand-50 text-txt-muted transition-colors cursor-pointer px-4 text-center"
            >
              <ImagePlus className="w-7 h-7 text-brand-500" aria-hidden />
              <span className="text-small font-medium text-txt-main">
                Haz clic o arrastra una foto aquí
              </span>
              <span className="text-caption text-txt-muted">
                JPG, PNG o WebP · podrás encuadrar y recortar antes de subir
              </span>
            </button>
          )}

          <Field label="Título (opcional)" htmlFor="photo-title">
            <Input
              id="photo-title"
              type="text"
              value={titulo}
              onChange={(e) => setTitulo(e.target.value)}
              placeholder="Ej. Torta de fresas con crema"
            />
          </Field>

          <Field label="Descripción (opcional)" htmlFor="photo-desc">
            <Textarea
              id="photo-desc"
              rows={2}
              value={descripcion}
              onChange={(e) => setDescripcion(e.target.value)}
              placeholder="Notas de decoración, iluminación o fecha del evento..."
            />
          </Field>

          <Field label="Receta asociada (opcional)" htmlFor="photo-recipe">
            <Select
              id="photo-recipe"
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

          <div className="flex justify-end gap-2 pt-2">
            <Button variant="secondary" onClick={onClose}>
              Cancelar
            </Button>
            <Button type="submit" loading={saving} disabled={!file}>
              Subir foto
            </Button>
          </div>
        </form>
      </Modal>

      <ImageCropModal
        open={cropOpen}
        file={rawFile}
        defaultPreset="4:3"
        allowAspectChange
        title="Ajustar y recortar foto"
        onCancel={() => setCropOpen(false)}
        onConfirm={handleCropConfirm}
      />
    </>
  );
}
