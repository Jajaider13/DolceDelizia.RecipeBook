import { useEffect, useState } from "react";
import { Droplets, Hash, Pencil, Plus, Scale, Trash2, Wheat } from "lucide-react";
import { ingredientsApi } from "./api";
import type { BaseUnit, Ingredient } from "./types";
import { IngredientModal } from "./IngredientModal";
import {
  Alert,
  Badge,
  Button,
  ConfirmDialog,
  DataTable,
  EmptyState,
  IconButton,
  PageHeader,
  SearchBar,
  Td,
  Tr,
  type BadgeVariant,
} from "../../components";

const unitMeta: Record<
  BaseUnit,
  { label: string; badge: BadgeVariant; bubble: string; Icon: typeof Scale }
> = {
  g: {
    label: "Gramos (g)",
    badge: "brand",
    bubble: "bg-brand-100 text-brand-700",
    Icon: Scale,
  },
  ml: {
    label: "Mililitros (ml)",
    badge: "sky",
    bubble: "bg-sky-100 text-sky-700",
    Icon: Droplets,
  },
  ud: {
    label: "Unidades (ud)",
    badge: "accent",
    bubble: "bg-accent-100 text-accent-700",
    Icon: Hash,
  },
};

export function IngredientsPage() {
  const [items, setItems] = useState<Ingredient[]>([]);
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Ingredient | null>(null);
  const [toDelete, setToDelete] = useState<Ingredient | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await ingredientsApi.list();
      setItems(data);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error cargando ingredientes",
      );
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const handleSave = async (data: {
    nombre: string;
    unidad_base: BaseUnit;
  }) => {
    if (editing) {
      await ingredientsApi.update(editing.id, data);
    } else {
      await ingredientsApi.create(data);
    }
    await load();
  };

  const confirmDelete = async () => {
    if (!toDelete) return;
    setError(null);
    setDeleting(true);
    try {
      await ingredientsApi.remove(toDelete.id);
      setToDelete(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo eliminar");
      setToDelete(null);
    } finally {
      setDeleting(false);
    }
  };

  const filtered = items.filter((i) =>
    i.nombre.toLowerCase().includes(search.toLowerCase()),
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Ingredientes"
        subtitle="Catálogo base de insumos para tus recetas"
        actions={
          <Button
            icon={<Plus className="w-4 h-4" />}
            onClick={() => {
              setEditing(null);
              setModalOpen(true);
            }}
          >
            Nuevo ingrediente
          </Button>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <SearchBar
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        placeholder="Buscar ingrediente..."
        aria-label="Buscar ingrediente"
        className="max-w-sm"
      />

      <DataTable
        headers={[
          { label: "ID" },
          { label: "Nombre" },
          { label: "Unidad base" },
          { label: "Acciones", align: "right" },
        ]}
        loading={loading}
        isEmpty={filtered.length === 0}
        emptyContent={
          <EmptyState
            icon={<Wheat />}
            title="No hay ingredientes"
            description={
              search
                ? "No se encontraron ingredientes con ese nombre."
                : "Agrega tus primeros insumos para usarlos en tus recetas."
            }
            action={
              !search && (
                <Button
                  icon={<Plus className="w-4 h-4" />}
                  onClick={() => {
                    setEditing(null);
                    setModalOpen(true);
                  }}
                >
                  Nuevo ingrediente
                </Button>
              )
            }
          />
        }
      >
        {filtered.map((ing) => {
          const meta = unitMeta[ing.unidad_base] ?? unitMeta.g;
          const Icon = meta.Icon;
          return (
            <Tr key={ing.id}>
              <Td className="text-txt-muted font-mono text-small">#{ing.id}</Td>
              <Td>
                <div className="flex items-center gap-2.5">
                  <span
                    className={`flex items-center justify-center w-7 h-7 rounded-control border border-current/15 shrink-0 ${meta.bubble}`}
                  >
                    <Icon className="w-3.5 h-3.5" aria-hidden />
                  </span>
                  <span className="font-medium text-txt-main">{ing.nombre}</span>
                </div>
              </Td>
              <Td>
                <Badge variant={meta.badge}>{meta.label}</Badge>
              </Td>
              <Td className="text-right">
                <div className="inline-flex items-center gap-1">
                  <IconButton
                    size="sm"
                    aria-label={`Editar ${ing.nombre}`}
                    title="Editar"
                    onClick={() => {
                      setEditing(ing);
                      setModalOpen(true);
                    }}
                  >
                    <Pencil className="w-4 h-4" />
                  </IconButton>
                  <IconButton
                    size="sm"
                    variant="danger"
                    aria-label={`Eliminar ${ing.nombre}`}
                    title="Eliminar"
                    onClick={() => setToDelete(ing)}
                  >
                    <Trash2 className="w-4 h-4" />
                  </IconButton>
                </div>
              </Td>
            </Tr>
          );
        })}
      </DataTable>

      <IngredientModal
        open={modalOpen}
        initial={editing}
        onClose={() => setModalOpen(false)}
        onSave={handleSave}
      />

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar ingrediente"
        message={
          <>
            ¿Seguro que deseas eliminar <strong>{toDelete?.nombre}</strong>?
          </>
        }
        loading={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
