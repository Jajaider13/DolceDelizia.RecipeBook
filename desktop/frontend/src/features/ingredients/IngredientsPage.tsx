import { useEffect, useState } from "react";
import {
  Droplets,
  Hash,
  History,
  Package,
  Pencil,
  Plus,
  Scale,
  Trash2,
  Wheat,
} from "lucide-react";
import { ingredientsApi } from "./api";
import type { BaseUnit, CreateIngredientInput, Ingredient } from "./types";
import { IngredientModal } from "./IngredientModal";
import { IngredientPriceHistoryModal } from "./IngredientPriceHistoryModal";
import { formatCOP, formatUnitCOP } from "../../lib/currency";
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
  SegmentedControl,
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

type IngredientFilter = "all" | "materia_prima" | "empaque" | "no_price";

export function IngredientsPage() {
  const [items, setItems] = useState<Ingredient[]>([]);
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState<IngredientFilter>("all");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Ingredient | null>(null);
  const [historyFor, setHistoryFor] = useState<Ingredient | null>(null);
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

  const handleSave = async (data: CreateIngredientInput) => {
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

  const filtered = items.filter((i) => {
    if (!i.nombre.toLowerCase().includes(search.toLowerCase())) return false;
    if (filter === "materia_prima") return i.tipo === "materia_prima";
    if (filter === "empaque") return i.tipo === "empaque";
    if (filter === "no_price") return !i.tiene_precio;
    return true;
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Ingredientes"
        subtitle="Catálogo base de insumos, empaques y precios en COP"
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

      <div className="flex flex-wrap items-center justify-between gap-3">
        <SearchBar
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Buscar ingrediente..."
          aria-label="Buscar ingrediente"
          className="max-w-sm"
        />

        <SegmentedControl<IngredientFilter>
          aria-label="Filtrar ingredientes"
          value={filter}
          onChange={setFilter}
          options={[
            { value: "all", label: "Todos" },
            { value: "materia_prima", label: "Materia prima" },
            { value: "empaque", label: "Empaques" },
            { value: "no_price", label: "Sin precio" },
          ]}
        />
      </div>

      <DataTable
        headers={[
          { label: "Insumo" },
          { label: "Tipo" },
          { label: "Presentación / Compra" },
          { label: "Costo unitario" },
          { label: "Acciones", align: "right" },
        ]}
        loading={loading}
        isEmpty={filtered.length === 0}
        emptyContent={
          <EmptyState
            icon={<Wheat />}
            title="No hay ingredientes"
            description={
              search || filter !== "all"
                ? "No se encontraron insumos con ese filtro."
                : "Agrega tus primeros insumos y precios para calcular costos."
            }
            action={
              !search &&
              filter === "all" && (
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
          const Icon = ing.tipo === "empaque" ? Package : meta.Icon;
          return (
            <Tr key={ing.id}>
              <Td>
                <div className="flex items-center gap-2.5">
                  <span
                    className={`flex items-center justify-center w-7 h-7 rounded-control border border-current/15 shrink-0 ${
                      ing.tipo === "empaque"
                        ? "bg-berry-100 text-berry-700"
                        : meta.bubble
                    }`}
                  >
                    <Icon className="w-3.5 h-3.5" aria-hidden />
                  </span>
                  <div className="min-w-0">
                    <span className="font-medium text-txt-main block truncate">
                      {ing.nombre}
                    </span>
                    <span className="text-caption text-txt-muted">
                      Base: {ing.unidad_base}
                      {ing.proveedor ? ` · ${ing.proveedor}` : ""}
                    </span>
                  </div>
                </div>
              </Td>
              <Td>
                <Badge
                  size="sm"
                  variant={ing.tipo === "empaque" ? "berry" : "mint"}
                >
                  {ing.tipo === "empaque" ? "Empaque" : "Materia prima"}
                </Badge>
              </Td>
              <Td className="font-mono text-small tabular-nums">
                {ing.precio_compra > 0 && ing.cantidad_compra > 0 ? (
                  <div>
                    <span className="text-txt-main">
                      {formatCOP(ing.precio_compra)}
                    </span>
                    <span className="block text-caption text-txt-muted">
                      {ing.cantidad_compra} {ing.unidad_compra || ing.unidad_base}
                      {ing.merma_pct > 0 ? ` · merma ${ing.merma_pct}%` : ""}
                    </span>
                  </div>
                ) : ing.precio_es_estimado ? (
                  <Badge size="sm" variant="accent">
                    Estimado directo
                  </Badge>
                ) : (
                  <span className="text-txt-light">—</span>
                )}
              </Td>
              <Td>
                {ing.tiene_precio ? (
                  <div className="flex items-center gap-1.5">
                    <span className="font-mono font-semibold text-small text-brand-700 tabular-nums">
                      {formatUnitCOP(ing.costo_por_unidad_base, ing.unidad_base)}
                    </span>
                    {ing.precio_es_estimado && (
                      <Badge size="sm" variant="accent">
                        Est.
                      </Badge>
                    )}
                  </div>
                ) : (
                  <Badge size="sm" variant="warning">
                    Sin precio
                  </Badge>
                )}
              </Td>
              <Td className="text-right">
                <div className="inline-flex items-center gap-1">
                  <IconButton
                    size="sm"
                    aria-label={`Historial de precios de ${ing.nombre}`}
                    title="Historial de precios"
                    onClick={() => setHistoryFor(ing)}
                  >
                    <History className="w-4 h-4" />
                  </IconButton>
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

      <IngredientPriceHistoryModal
        ingredient={historyFor}
        onClose={() => setHistoryFor(null)}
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
