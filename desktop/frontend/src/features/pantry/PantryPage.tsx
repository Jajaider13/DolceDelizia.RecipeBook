import { useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  CheckCircle2,
  Minus,
  Package,
  PackageX,
  Pencil,
  Plus,
  Trash2,
  Wheat,
} from "lucide-react";
import { ingredientsApi } from "../ingredients/api";
import type { Ingredient } from "../ingredients/types";
import { pantryApi } from "./api";
import { PantryModal } from "./PantryModal";
import type {
  CreatePantryInput,
  PantryCategory,
  PantryItem,
  UpdatePantryInput,
} from "./types";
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
  SegmentedControl,
  Select,
  Skeleton,
  type BadgeVariant,
} from "../../components";

const categoryMeta: Record<
  PantryCategory,
  { label: string; badge: BadgeVariant }
> = {
  lacteos: { label: "Lácteos", badge: "sky" },
  reposteria: { label: "Repostería", badge: "brand" },
  frutas: { label: "Frutas", badge: "mint" },
  galletas: { label: "Galletas", badge: "accent" },
  otros: { label: "Otros", badge: "subtle" },
};

type StockFilter = "all" | "in_stock" | "low_stock" | "out";

function adjustStep(unit: string): number {
  const u = unit.trim().toLowerCase();
  if (u === "g" || u === "ml") return 50;
  return 1;
}

export function PantryPage() {
  const [items, setItems] = useState<PantryItem[]>([]);
  const [ingredients, setIngredients] = useState<Ingredient[]>([]);
  const [search, setSearch] = useState("");
  const [categoria, setCategoria] = useState("");
  const [stockFilter, setStockFilter] = useState<StockFilter>("all");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<PantryItem | null>(null);
  const [toDelete, setToDelete] = useState<PantryItem | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [adjustingId, setAdjustingId] = useState<number | null>(null);
  const [pulsingId, setPulsingId] = useState<number | null>(null);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const [pantryList, ingList] = await Promise.all([
        pantryApi.list(),
        ingredientsApi.list(),
      ]);
      setItems(pantryList);
      setIngredients(ingList);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error cargando la despensa",
      );
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const counts = useMemo(() => {
    let inStock = 0;
    let lowStock = 0;
    let out = 0;
    for (const item of items) {
      if (!item.en_stock) out += 1;
      else if (item.stock_bajo) lowStock += 1;
      else inStock += 1;
    }
    return { inStock, lowStock, out };
  }, [items]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return items.filter((item) => {
      if (categoria && item.categoria !== categoria) return false;
      if (stockFilter === "in_stock" && !item.en_stock) return false;
      if (stockFilter === "low_stock" && (!item.en_stock || !item.stock_bajo)) {
        return false;
      }
      if (stockFilter === "out" && item.en_stock) return false;
      if (
        q &&
        !item.nombre.toLowerCase().includes(q) &&
        !(item.notas ?? "").toLowerCase().includes(q)
      ) {
        return false;
      }
      return true;
    });
  }, [items, categoria, stockFilter, search]);

  const handleSave = async (input: CreatePantryInput | UpdatePantryInput) => {
    if (editing) {
      await pantryApi.update(editing.id, input as UpdatePantryInput);
    } else {
      await pantryApi.create(input as CreatePantryInput);
    }
    await load();
  };

  const handleAdjust = async (item: PantryItem, direction: 1 | -1) => {
    const step = adjustStep(item.unidad) * direction;
    setError(null);
    setAdjustingId(item.id);
    try {
      const updated = await pantryApi.adjust(item.id, step);
      setItems((prev) => prev.map((it) => (it.id === item.id ? updated : it)));
      setPulsingId(item.id);
      window.setTimeout(() => {
        setPulsingId((cur) => (cur === item.id ? null : cur));
      }, 650);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "No se pudo ajustar el stock",
      );
    } finally {
      setAdjustingId(null);
    }
  };

  const confirmDelete = async () => {
    if (!toDelete) return;
    setError(null);
    setDeleting(true);
    try {
      await pantryApi.remove(toDelete.id);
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
        title="Mi Despensa"
        subtitle="Controla tu stock en tiempo real y evita quedarte sin insumos"
        actions={
          <Button
            icon={<Plus className="w-4 h-4" />}
            onClick={() => {
              setEditing(null);
              setModalOpen(true);
            }}
          >
            Agregar insumo
          </Button>
        }
      />

      {error && <Alert kind="danger">{error}</Alert>}

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <Card tone="mint" className="flex items-center gap-3.5 py-4">
          <span className="flex items-center justify-center w-10 h-10 rounded-control bg-mint-200/80 text-mint-700 shrink-0">
            <CheckCircle2 className="w-5 h-5" aria-hidden />
          </span>
          <div>
            <p className="font-heading text-h1 leading-none text-txt-main">
              {loading ? "—" : counts.inStock}
            </p>
            <p className="text-caption text-txt-muted mt-1">Con stock óptimo</p>
          </div>
        </Card>

        <Card tone="cream" className="flex items-center gap-3.5 py-4">
          <span className="flex items-center justify-center w-10 h-10 rounded-control bg-accent-200/80 text-accent-700 shrink-0">
            <AlertTriangle className="w-5 h-5" aria-hidden />
          </span>
          <div>
            <p className="font-heading text-h1 leading-none text-txt-main">
              {loading ? "—" : counts.lowStock}
            </p>
            <p className="text-caption text-txt-muted mt-1">Stock bajo</p>
          </div>
        </Card>

        <Card tone="berry" className="flex items-center gap-3.5 py-4">
          <span className="flex items-center justify-center w-10 h-10 rounded-control bg-berry-200/80 text-berry-700 shrink-0">
            <PackageX className="w-5 h-5" aria-hidden />
          </span>
          <div>
            <p className="font-heading text-h1 leading-none text-txt-main">
              {loading ? "—" : counts.out}
            </p>
            <p className="text-caption text-txt-muted mt-1">Agotados</p>
          </div>
        </Card>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <SearchBar
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Buscar en despensa..."
          aria-label="Buscar en despensa"
          className="w-full sm:w-64"
        />

        <Select
          aria-label="Categoría"
          value={categoria}
          onChange={(e) => setCategoria(e.target.value)}
          className="w-auto min-w-44"
        >
          <option value="">Todas las categorías</option>
          <option value="lacteos">Lácteos</option>
          <option value="reposteria">Repostería</option>
          <option value="frutas">Frutas</option>
          <option value="galletas">Galletas</option>
          <option value="otros">Otros</option>
        </Select>

        <SegmentedControl<StockFilter>
          aria-label="Filtrar por estado de stock"
          value={stockFilter}
          onChange={setStockFilter}
          options={[
            { value: "all", label: "Todos" },
            { value: "in_stock", label: "En stock" },
            { value: "low_stock", label: "Bajo" },
            { value: "out", label: "Agotados" },
          ]}
        />
      </div>

      {loading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {[0, 1, 2, 3, 4, 5].map((i) => (
            <Skeleton key={i} className="h-44 w-full rounded-card" />
          ))}
        </div>
      ) : filtered.length === 0 ? (
        <EmptyState
          icon={<Package />}
          title="Tu despensa está vacía"
          description={
            search || categoria || stockFilter !== "all"
              ? "No hay insumos que coincidan con los filtros seleccionados."
              : "Agrega tus insumos disponibles para llevar el control de stock en cocina."
          }
          action={
            !search &&
            !categoria &&
            stockFilter === "all" && (
              <Button
                icon={<Plus className="w-4 h-4" />}
                onClick={() => {
                  setEditing(null);
                  setModalOpen(true);
                }}
              >
                Agregar insumo
              </Button>
            )
          }
        />
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {filtered.map((item) => {
            const cat = categoryMeta[item.categoria] ?? categoryMeta.otros;
            const statusVariant: BadgeVariant = !item.en_stock
              ? "danger"
              : item.stock_bajo
                ? "warning"
                : "success";
            const statusLabel = !item.en_stock
              ? "Agotado"
              : item.stock_bajo
                ? "Stock bajo"
                : "En stock";
            const step = adjustStep(item.unidad);
            const busy = adjustingId === item.id;

            return (
              <Card
                key={item.id}
                tone={!item.en_stock ? "berry" : item.stock_bajo ? "cream" : "default"}
                className="flex flex-col justify-between gap-4 hover-lift"
              >
                <div className="space-y-2.5">
                  <div className="flex items-start justify-between gap-2">
                    <div className="min-w-0">
                      <h3 className="font-heading text-h2 text-txt-main truncate">
                        {item.nombre}
                      </h3>
                      <div className="flex flex-wrap items-center gap-1.5 mt-1.5">
                        <Badge variant={cat.badge} size="sm">
                          {cat.label}
                        </Badge>
                        <Badge variant={statusVariant} size="sm">
                          {statusLabel}
                        </Badge>
                      </div>
                    </div>

                    <div className="flex items-center gap-1 shrink-0">
                      <IconButton
                        size="sm"
                        aria-label={`Editar ${item.nombre}`}
                        title="Editar"
                        onClick={() => {
                          setEditing(item);
                          setModalOpen(true);
                        }}
                      >
                        <Pencil className="w-4 h-4" />
                      </IconButton>
                      <IconButton
                        size="sm"
                        variant="danger"
                        aria-label={`Eliminar ${item.nombre}`}
                        title="Eliminar"
                        onClick={() => setToDelete(item)}
                      >
                        <Trash2 className="w-4 h-4" />
                      </IconButton>
                    </div>
                  </div>

                  {item.ingrediente_nombre && (
                    <p className="inline-flex items-center gap-1.5 text-caption text-txt-muted">
                      <Wheat className="w-3.5 h-3.5 text-mint-500" aria-hidden />
                      Vinculado a: {item.ingrediente_nombre}
                    </p>
                  )}

                  {item.notas && (
                    <p className="text-caption text-txt-muted line-clamp-2">
                      {item.notas}
                    </p>
                  )}
                </div>

                <div className="flex items-center justify-between gap-3 pt-3 border-t border-brand-light">
                  <div className="flex items-center gap-2">
                    <Badge
                      variant={statusVariant}
                      pulse={pulsingId === item.id}
                      className="font-mono"
                    >
                      {item.cantidad} {item.unidad}
                    </Badge>
                    {item.punto_reorden > 0 && (
                      <span className="text-caption text-txt-muted">
                        mín. {item.punto_reorden}
                      </span>
                    )}
                  </div>

                  <div className="inline-flex items-center gap-1.5">
                    <IconButton
                      size="sm"
                      variant="secondary"
                      disabled={busy || item.cantidad <= 0}
                      aria-label={`Restar ${step} ${item.unidad} a ${item.nombre}`}
                      title={`-${step} ${item.unidad}`}
                      onClick={() => handleAdjust(item, -1)}
                    >
                      <Minus className="w-4 h-4" />
                    </IconButton>
                    <IconButton
                      size="sm"
                      variant="secondary"
                      disabled={busy}
                      aria-label={`Sumar ${step} ${item.unidad} a ${item.nombre}`}
                      title={`+${step} ${item.unidad}`}
                      onClick={() => handleAdjust(item, 1)}
                    >
                      <Plus className="w-4 h-4" />
                    </IconButton>
                  </div>
                </div>
              </Card>
            );
          })}
        </div>
      )}

      <PantryModal
        open={modalOpen}
        initial={editing}
        ingredients={ingredients}
        onClose={() => setModalOpen(false)}
        onSave={handleSave}
      />

      <ConfirmDialog
        open={Boolean(toDelete)}
        title="Eliminar de despensa"
        message={
          <>
            ¿Seguro que deseas eliminar <strong>{toDelete?.nombre}</strong> de tu
            despensa?
          </>
        }
        loading={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  );
}
