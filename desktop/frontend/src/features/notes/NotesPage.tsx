import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  BookOpen,
  NotebookPen,
  Pencil,
  Pin,
  Plus,
  Tag,
  Trash2,
} from "lucide-react";
import { recipesApi } from "../recipes/api";
import type { Recipe } from "../recipes/types";
import { notesApi } from "./api";
import { NoteModal } from "./NoteModal";
import type { CreateNoteInput, Note, UpdateNoteInput } from "./types";
import {
  Alert,
  Badge,
  Button,
  Card,
  ConfirmDialog,
  EmptyState,
  IconButton,
  PageHeader,
  SearchBar,
  Skeleton,
} from "../../components";

function formatShortDate(iso: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleDateString("es-ES", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

export function NotesPage() {
  const [notes, setNotes] = useState<Note[]>([]);
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [search, setSearch] = useState("");
  const [selectedTag, setSelectedTag] = useState("");
  const [onlyPinned, setOnlyPinned] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Note | null>(null);
  const [toDelete, setToDelete] = useState<Note | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const [noteList, recList] = await Promise.all([
        notesApi.list(),
        recipesApi.list(),
      ]);
      setNotes(noteList);
      setRecipes(recList);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error cargando notas");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const availableTags = useMemo(() => {
    const map = new Map<string, string>();
    for (const n of notes) {
      const t = (n.etiqueta ?? "").trim();
      if (t && !map.has(t.toLowerCase())) {
        map.set(t.toLowerCase(), t);
      }
    }
    return Array.from(map.values()).sort((a, b) => a.localeCompare(b));
  }, [notes]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return notes.filter((n) => {
      if (onlyPinned && !n.fijada) return false;
      if (
        selectedTag &&
        (n.etiqueta ?? "").toLowerCase() !== selectedTag.toLowerCase()
      ) {
        return false;
      }
      if (
        q &&
        !n.titulo.toLowerCase().includes(q) &&
        !n.contenido.toLowerCase().includes(q) &&
        !(n.etiqueta ?? "").toLowerCase().includes(q)
      ) {
        return false;
      }
      return true;
    });
  }, [notes, onlyPinned, selectedTag, search]);

  const handleSave = async (input: CreateNoteInput | UpdateNoteInput) => {
    if (editing) {
      await notesApi.update(editing.id, input as UpdateNoteInput);
    } else {
      await notesApi.create(input as CreateNoteInput);
    }
    await load();
  };

  const handleTogglePin = async (note: Note) => {
    setError(null);
    try {
      await notesApi.update(note.id, { fijada: !note.fijada });
      await load();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo actualizar la nota",
      );
    }
  };

  const confirmDelete = async () => {
    if (!toDelete) return;
    setError(null);
    setDeleting(true);
    try {
      await notesApi.remove(toDelete.id);
      setToDelete(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo eliminar");
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Mis Notas"
        subtitle="Ideas creativas, trucos de horneado y recordatorios de cocina"
        actions={
          <Button
            icon={<Plus className="w-4 h-4" />}
            onClick={() => {
              setEditing(null);
              setModalOpen(true);
            }}
          >
            Nueva nota
          </Button>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="flex flex-wrap items-center gap-3">
        <SearchBar
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Buscar en tus notas..."
          aria-label="Buscar notas"
          className="flex-1 min-w-52 max-w-sm"
        />

        <Button
          variant={onlyPinned ? "accent" : "secondary"}
          icon={
            <Pin className={`w-4 h-4 ${onlyPinned ? "fill-current" : ""}`} />
          }
          onClick={() => setOnlyPinned((v) => !v)}
          aria-pressed={onlyPinned}
        >
          Solo fijadas
        </Button>

        {availableTags.length > 0 && (
          <div className="flex flex-wrap items-center gap-1.5">
            <button
              type="button"
              onClick={() => setSelectedTag("")}
              className={`rounded-pill px-3 py-1 text-caption transition-colors cursor-pointer border ${
                selectedTag === ""
                  ? "bg-brand-100 text-brand-900 border-brand-300"
                  : "bg-surface text-txt-muted border-brand-light hover:text-txt-main"
              }`}
            >
              Todas
            </button>
            {availableTags.map((tag) => (
              <button
                key={tag}
                type="button"
                onClick={() =>
                  setSelectedTag((cur) => (cur === tag ? "" : tag))
                }
                className={`inline-flex items-center gap-1 rounded-pill px-3 py-1 text-caption transition-colors cursor-pointer border ${
                  selectedTag.toLowerCase() === tag.toLowerCase()
                    ? "bg-brand-100 text-brand-900 border-brand-300"
                    : "bg-surface text-txt-muted border-brand-light hover:text-txt-main"
                }`}
              >
                <Tag className="w-3 h-3" aria-hidden />
                {tag}
              </button>
            ))}
          </div>
        )}
      </div>

      {loading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
          {[0, 1, 2].map((i) => (
            <Skeleton key={i} className="h-44 w-full rounded-card" />
          ))}
        </div>
      ) : filtered.length === 0 ? (
        <EmptyState
          icon={<NotebookPen />}
          title="No hay notas todavía"
          description={
            search || selectedTag || onlyPinned
              ? "Prueba ajustando los filtros para encontrar tu nota."
              : "Anota trucos de temperatura, combinaciones de sabores o ideas nuevas."
          }
          action={
            !search &&
            !selectedTag &&
            !onlyPinned && (
              <Button
                icon={<Plus className="w-4 h-4" />}
                onClick={() => {
                  setEditing(null);
                  setModalOpen(true);
                }}
              >
                Nueva nota
              </Button>
            )
          }
        />
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
          {filtered.map((note) => (
            <Card
              key={note.id}
              tone={note.fijada ? "cream" : "default"}
              className="flex flex-col justify-between gap-4 hover-lift"
            >
              <div className="space-y-3">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <h3 className="font-heading text-h2 text-txt-main leading-snug">
                      {note.titulo}
                    </h3>
                    {note.etiqueta && (
                      <div className="mt-1.5">
                        <Badge
                          variant={note.fijada ? "accent" : "brand"}
                          size="sm"
                        >
                          {note.etiqueta}
                        </Badge>
                      </div>
                    )}
                  </div>

                  <div className="flex items-center gap-1 shrink-0">
                    <IconButton
                      size="sm"
                      aria-label={
                        note.fijada
                          ? `Desfijar ${note.titulo}`
                          : `Fijar ${note.titulo}`
                      }
                      title={note.fijada ? "Desfijar" : "Fijar"}
                      onClick={() => handleTogglePin(note)}
                      className={note.fijada ? "text-accent-700" : undefined}
                    >
                      <Pin
                        className={`w-4 h-4 ${note.fijada ? "fill-current" : ""}`}
                      />
                    </IconButton>
                    <IconButton
                      size="sm"
                      aria-label={`Editar ${note.titulo}`}
                      title="Editar"
                      onClick={() => {
                        setEditing(note);
                        setModalOpen(true);
                      }}
                    >
                      <Pencil className="w-4 h-4" />
                    </IconButton>
                    <IconButton
                      size="sm"
                      variant="danger"
                      aria-label={`Eliminar ${note.titulo}`}
                      title="Eliminar"
                      onClick={() => setToDelete(note)}
                    >
                      <Trash2 className="w-4 h-4" />
                    </IconButton>
                  </div>
                </div>

                {note.contenido ? (
                  <p className="text-small text-txt-main whitespace-pre-wrap break-words">
                    {note.contenido}
                  </p>
                ) : (
                  <p className="text-caption text-txt-light italic">
                    Sin contenido adicional.
                  </p>
                )}
              </div>

              <div className="flex items-center justify-between gap-2 pt-3 border-t border-brand-light text-caption text-txt-muted">
                {note.receta_id && note.receta_nombre ? (
                  <Link
                    to={`/recipes/${note.receta_id}`}
                    className="inline-flex items-center gap-1.5 text-brand-700 hover:underline truncate"
                  >
                    <BookOpen className="w-3.5 h-3.5 shrink-0" aria-hidden />
                    <span className="truncate">{note.receta_nombre}</span>
                  </Link>
                ) : (
                  <span />
                )}
                <span className="shrink-0">
                  {formatShortDate(note.updated_at || note.created_at)}
                </span>
              </div>
            </Card>
          ))}
        </div>
      )}

      <NoteModal
        open={modalOpen}
        initial={editing}
        recipes={recipes}
        onClose={() => setModalOpen(false)}
        onSave={handleSave}
      />

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar nota"
        message={
          <>
            ¿Seguro que deseas eliminar la nota{" "}
            <strong>{toDelete?.titulo}</strong>?
          </>
        }
        loading={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
