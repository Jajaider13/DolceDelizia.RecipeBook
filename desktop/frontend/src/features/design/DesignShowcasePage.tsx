import { useState } from "react";
import { BookOpen, CheckCircle2, CirclePlay, Plus, Trash2, Wheat } from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  EmptyState,
  Field,
  Heart,
  IconButton,
  Input,
  KeyValueRow,
  Modal,
  PageHeader,
  ProgressBar,
  SegmentedControl,
  Select,
  Skeleton,
  Sparkles,
  Spinner,
  StatCard,
  Textarea,
} from "../../components";

const swatches = [
  "bg-app",
  "bg-surface",
  "bg-surface-subtle",
  "bg-surface-tint",
  "bg-brand-100",
  "bg-brand-500",
  "bg-brand-700",
  "bg-accent-100",
  "bg-accent-500",
  "bg-mint-100",
  "bg-mint-500",
  "bg-sky-100",
  "bg-sky-500",
  "bg-berry-100",
  "bg-berry-500",
  "bg-success",
  "bg-warning",
  "bg-danger",
  "bg-info",
];

export function DesignShowcasePage() {
  const [seg, setSeg] = useState("a");
  const [modalOpen, setModalOpen] = useState(false);

  return (
    <div className="space-y-6">
      <PageHeader
        title="Sistema de diseño"
        subtitle="Paleta lavanda + sub-tonos pastel (crema, menta, cielo, frambuesa) y componentes"
        actions={
          <Button variant="secondary" onClick={() => setModalOpen(true)}>
            Probar Modal
          </Button>
        }
      />

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-5">
        <StatCard to="/recipes" tone="brand" icon={<BookOpen />} value={12} label="Recetas" />
        <StatCard to="/ingredients" tone="cream" icon={<Wheat />} value={24} label="Ingredientes" />
        <StatCard to="/executions" tone="sky" icon={<CirclePlay />} value={3} label="En producción" />
        <StatCard to="/executions" tone="mint" icon={<CheckCircle2 />} value={18} label="Completadas" />
      </div>

      <Card>
        <CardHeader title="Paleta y sub-tonos pastel" />
        <div className="grid grid-cols-4 sm:grid-cols-6 lg:grid-cols-10 gap-2.5">
          {swatches.map((s) => (
            <div key={s} className="text-caption">
              <div className={`${s} h-10 rounded-control border border-brand-light`} />
              <p className="mt-1 text-txt-muted truncate">{s.replace("bg-", "")}</p>
            </div>
          ))}
        </div>
      </Card>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <CardHeader title="Botones y etiquetas" />
          <div className="flex flex-wrap gap-2 mb-4">
            <Button icon={<Plus className="w-4 h-4" />}>Primario</Button>
            <Button variant="secondary">Secundario</Button>
            <Button variant="ghost">Ghost</Button>
            <Button variant="accent">Crema</Button>
            <Button variant="mint">Menta</Button>
            <Button variant="success">Éxito</Button>
            <Button variant="danger">Peligro</Button>
            <Button variant="danger-outline">Cancelar tanda</Button>
            <IconButton aria-label="Eliminar" variant="danger">
              <Trash2 className="w-4 h-4" />
            </IconButton>
          </div>
          <div className="flex flex-wrap gap-2">
            {(
              [
                "brand",
                "subtle",
                "outline",
                "accent",
                "mint",
                "sky",
                "berry",
                "success",
                "warning",
                "danger",
                "info",
              ] as const
            ).map((v) => (
              <Badge key={v} variant={v}>
                {v}
              </Badge>
            ))}
          </div>
        </Card>

        <Card>
          <CardHeader title="Alertas y estados" />
          <div className="space-y-2">
            <Alert kind="danger">Error: No se pudo conectar con el servidor</Alert>
            <Alert kind="warning">Atención: La merma supera el 5% esperado</Alert>
            <Alert kind="success">Receta guardada y calibrada correctamente</Alert>
            <Alert kind="info">Tip: Usa el escalador para calcular el mise en place</Alert>
            <div className="flex items-center gap-3 pt-1">
              <Spinner />
              <Skeleton className="h-6 flex-1" />
            </div>
          </div>
        </Card>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <CardHeader title="Formularios" />
          <div className="grid sm:grid-cols-2 gap-3">
            <Field label="Nombre" htmlFor="n" hint="Ayuda">
              <Input id="n" placeholder="Crema pastelera" />
            </Field>
            <Field label="Unidad" htmlFor="u">
              <Select id="u">
                <option>g</option>
                <option>ml</option>
              </Select>
            </Field>
            <Field label="Con error" htmlFor="e" error="Campo obligatorio">
              <Input id="e" />
            </Field>
            <Field label="Notas" htmlFor="t">
              <Textarea id="t" rows={2} />
            </Field>
          </div>
          <div className="mt-3">
            <SegmentedControl
              value={seg}
              onChange={setSeg}
              options={[
                { value: "a", label: "Por rendimiento" },
                { value: "b", label: "Por factor" },
              ]}
            />
          </div>
        </Card>

        <Card tone="mint">
          <CardHeader title="Tarjetas tintadas y barras" icon={<Heart />} iconTone="mint" actionTo="/" />
          <ul>
            <KeyValueRow label="Leche condensada" value="2 und" />
            <KeyValueRow label="Crema de leche" value="1 und" hint="(fría)" />
          </ul>
          <div className="mt-3 space-y-2">
            <ProgressBar value={72} tone="brand" />
            <ProgressBar value={55} tone="accent" />
            <ProgressBar value={85} tone="mint" />
            <ProgressBar value={40} tone="sky" />
          </div>
        </Card>
      </div>

      <Card>
        <EmptyState
          icon={<Sparkles className="stroke-current" />}
          title="Aún no hay nada"
          description="Mensaje vacío de ejemplo."
          action={<Button>Crear</Button>}
        />
      </Card>

      <Modal
        open={modalOpen}
        title="Modal de prueba"
        subtitle="Verifica el contraste en tema claro y oscuro"
        onClose={() => setModalOpen(false)}
      >
        <p className="text-small text-txt-muted mb-4">
          Este modal usa <code className="font-mono">bg-surface-elevated</code> para
          mantener profundidad y legibilidad en modo oscuro sin verse blanco.
        </p>
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={() => setModalOpen(false)}>
            Cerrar
          </Button>
          <Button onClick={() => setModalOpen(false)}>Aceptar</Button>
        </div>
      </Modal>
    </div>
  );
}
