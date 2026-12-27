import { useState } from "react";
import { Link } from "react-router-dom";
import {
  Check,
  Copy,
  CreditCard,
  MapPin,
  Pencil,
  Play,
  Plus,
  Trash2,
} from "lucide-react";
import type { Order, OrderPayment, OrderStatus, PaymentMethod } from "./types";
import {
  buildOrderWhatsAppSummary,
  orderStatusMeta,
  paymentMethodLabels,
  paymentStatusMeta,
} from "./orderUtils";
import { mediaUrl } from "../../api/client";
import { formatCOP } from "../../lib/currency";
import {
  Alert,
  Badge,
  Button,
  ConfirmDialog,
  Field,
  IconButton,
  Input,
  Modal,
  NumberInput,
  ProgressBar,
  Select,
} from "../../components";

interface Props {
  order: Order | null;
  onClose: () => void;
  onEdit: (order: Order) => void;
  onChangeStatus: (id: number, estado: OrderStatus) => Promise<void>;
  onAddPayment: (
    orderId: number,
    data: {
      monto_cop: number;
      metodo: PaymentMethod;
      referencia: string;
      notas: string;
    },
  ) => Promise<void>;
  onDeletePayment: (orderId: number, paymentId: number) => Promise<void>;
  onStartProduction: (orderId: number, itemId: number) => Promise<void>;
}

export function OrderDetailModal({
  order,
  onClose,
  onEdit,
  onChangeStatus,
  onAddPayment,
  onDeletePayment,
  onStartProduction,
}: Props) {
  const [monto, setMonto] = useState<number | undefined>(undefined);
  const [metodo, setMetodo] = useState<PaymentMethod>("nequi");
  const [referencia, setReferencia] = useState("");
  const [notas, setNotas] = useState("");
  const [addingPay, setAddingPay] = useState(false);
  const [startingItemId, setStartingItemId] = useState<number | null>(null);
  const [payToDelete, setPayToDelete] = useState<OrderPayment | null>(null);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (!order) return null;

  const stMeta = orderStatusMeta[order.estado];
  const payMeta = paymentStatusMeta[order.estado_pago];
  const paidPct =
    order.total_cop > 0
      ? Math.min(100, Math.round((order.total_pagado_cop / order.total_cop) * 100))
      : 0;

  const handlePaySubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!monto || monto <= 0) {
      setError("Ingresa un monto de abono mayor a 0.");
      return;
    }
    setError(null);
    setAddingPay(true);
    try {
      await onAddPayment(order.id, {
        monto_cop: monto,
        metodo,
        referencia: referencia.trim(),
        notas: notas.trim(),
      });
      setMonto(undefined);
      setReferencia("");
      setNotas("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error registrando pago");
    } finally {
      setAddingPay(false);
    }
  };

  const handleStartProd = async (itemId: number) => {
    setError(null);
    setStartingItemId(itemId);
    try {
      await onStartProduction(order.id, itemId);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Error iniciando producción",
      );
    } finally {
      setStartingItemId(null);
    }
  };

  const handleCopyWA = async () => {
    try {
      await navigator.clipboard.writeText(buildOrderWhatsAppSummary(order));
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setError("No se pudo copiar al portapapeles.");
    }
  };

  return (
    <>
      <Modal
        open={Boolean(order)}
        title={`${order.codigo} · ${order.cliente_nombre}`}
        subtitle={
          order.fecha_entrega
            ? `Entrega: ${order.fecha_entrega}${order.hora_entrega ? ` · ${order.hora_entrega}` : ""}`
            : "Sin fecha de entrega definida"
        }
        onClose={onClose}
        size="lg"
      >
        <div className="space-y-5">
          {error && <Alert kind="danger">{error}</Alert>}

          {/* Barra superior de estado y acciones */}
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-control bg-surface-subtle border border-brand-light p-3">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant={stMeta.variant}>{stMeta.label}</Badge>
              <Badge variant={payMeta.variant}>{payMeta.label}</Badge>
              <Select
                aria-label="Cambiar estado del pedido"
                value={order.estado}
                onChange={(e) =>
                  onChangeStatus(order.id, e.target.value as OrderStatus)
                }
                className="w-auto min-w-40"
              >
                <option value="cotizado">Cotizado</option>
                <option value="confirmado">Confirmado</option>
                <option value="en_produccion">En producción</option>
                <option value="listo">Listo</option>
                <option value="entregado">Entregado</option>
                <option value="cancelado">Cancelado</option>
              </Select>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              <Button
                size="sm"
                variant={copied ? "mint" : "secondary"}
                icon={
                  copied ? (
                    <Check className="w-3.5 h-3.5" />
                  ) : (
                    <Copy className="w-3.5 h-3.5" />
                  )
                }
                onClick={handleCopyWA}
              >
                {copied ? "Copiado" : "Resumen WhatsApp"}
              </Button>
              <Button
                size="sm"
                variant="secondary"
                icon={<Pencil className="w-3.5 h-3.5" />}
                onClick={() => onEdit(order)}
              >
                Editar
              </Button>
            </div>
          </div>

          {/* Info entrega + referencia */}
          <div className="grid grid-cols-1 sm:grid-cols-12 gap-4">
            <div className="sm:col-span-8 space-y-2 text-small">
              {order.cliente_telefono && (
                <p className="text-txt-muted">
                  <strong className="text-txt-main">Teléfono:</strong>{" "}
                  {order.cliente_telefono}
                </p>
              )}
              <p className="text-txt-muted flex items-center gap-1.5">
                <MapPin className="w-4 h-4 text-brand-500 shrink-0" aria-hidden />
                <strong className="text-txt-main">
                  {order.tipo_entrega === "domicilio"
                    ? "Domicilio:"
                    : "Recoge en punto"}
                </strong>
                {order.direccion_entrega && (
                  <span>{order.direccion_entrega}</span>
                )}
              </p>
              {order.tematica && (
                <p className="text-txt-muted">
                  <strong className="text-txt-main">Temática:</strong>{" "}
                  {order.tematica}
                </p>
              )}
              {order.dedicatoria && (
                <p className="text-txt-muted">
                  <strong className="text-txt-main">Dedicatoria:</strong> “
                  {order.dedicatoria}”
                </p>
              )}
              {order.notas && (
                <p className="text-txt-muted">
                  <strong className="text-txt-main">Notas:</strong> {order.notas}
                </p>
              )}
            </div>

            {order.imagen_referencia_url && (
              <div className="sm:col-span-4">
                <img
                  src={mediaUrl(order.imagen_referencia_url)}
                  alt="Referencia del pedido"
                  className="w-full h-36 object-cover rounded-control border border-brand-light"
                />
              </div>
            )}
          </div>

          {/* Ítems y botón Iniciar Producción */}
          <div className="rounded-card border border-brand-light bg-surface p-4 space-y-3">
            <h4 className="font-heading text-h3 text-txt-main">
              Productos del pedido
            </h4>
            <div className="divide-y divide-brand-light/70">
              {order.items.map((it) => (
                <div
                  key={it.id}
                  className="py-2.5 flex flex-wrap items-center justify-between gap-3"
                >
                  <div className="space-y-0.5 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium text-txt-main">
                        {it.nombre}
                      </span>
                      <Badge
                        size="sm"
                        variant={it.tipo === "receta" ? "mint" : "berry"}
                      >
                        {it.cantidad} {it.unidad}
                      </Badge>
                    </div>
                    <p className="text-caption text-txt-muted font-mono tabular-nums">
                      Costo: {formatCOP(it.costo_operativo_cop)} · Precio:{" "}
                      <strong className="text-txt-main">
                        {formatCOP(it.subtotal_cop)}
                      </strong>
                    </p>
                  </div>

                  <div className="shrink-0">
                    {it.tipo === "receta" && it.id ? (
                      it.ejecucion_id ? (
                        <Link to="/executions">
                          <Badge variant="sky" size="sm">
                            Producción · Tanda #{it.ejecucion_id}
                          </Badge>
                        </Link>
                      ) : (
                        <Button
                          size="sm"
                          variant="success"
                          icon={<Play className="w-3.5 h-3.5" />}
                          loading={startingItemId === it.id}
                          onClick={() => handleStartProd(it.id!)}
                        >
                          Iniciar producción
                        </Button>
                      )
                    ) : null}
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Pagos y abonos */}
          <div className="rounded-card border border-brand-light bg-surface-subtle/60 p-4 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <CreditCard className="w-4 h-4 text-brand-600" aria-hidden />
                <h4 className="font-heading text-h3 text-txt-main">
                  Abonos y saldo (COP)
                </h4>
              </div>
              <span className="text-caption font-mono text-txt-muted">
                {paidPct}% pagado
              </span>
            </div>

            <ProgressBar value={paidPct} tone="mint" />

            <div className="grid grid-cols-3 gap-3 text-center">
              <div className="rounded-control bg-surface border border-brand-light p-2.5">
                <span className="text-caption text-txt-muted block">Total</span>
                <span className="font-heading text-h3 font-mono tabular-nums text-txt-main">
                  {formatCOP(order.total_cop)}
                </span>
              </div>
              <div className="rounded-control bg-mint-50 border border-mint-200 p-2.5">
                <span className="text-caption text-txt-muted block">
                  Abonado
                </span>
                <span className="font-heading text-h3 font-mono tabular-nums text-success">
                  {formatCOP(order.total_pagado_cop)}
                </span>
              </div>
              <div className="rounded-control bg-brand-50 border border-brand-200 p-2.5">
                <span className="text-caption text-txt-muted block">
                  Saldo pendiente
                </span>
                <span className="font-heading text-h3 font-mono tabular-nums text-brand-700">
                  {formatCOP(order.saldo_pendiente_cop)}
                </span>
              </div>
            </div>

            {order.pagos.length > 0 && (
              <div className="divide-y divide-brand-light rounded-control border border-brand-light bg-surface overflow-hidden">
                {order.pagos.map((p) => (
                  <div
                    key={p.id}
                    className="px-3 py-2 flex items-center justify-between gap-3 text-small"
                  >
                    <div className="flex flex-wrap items-center gap-2 min-w-0">
                      <span className="font-mono font-semibold text-success tabular-nums">
                        +{formatCOP(p.monto_cop)}
                      </span>
                      <Badge size="sm" variant="brand">
                        {paymentMethodLabels[p.metodo] ?? p.metodo}
                      </Badge>
                      {p.referencia && (
                        <span className="text-caption text-txt-muted font-mono">
                          Ref: {p.referencia}
                        </span>
                      )}
                      {p.notas && (
                        <span className="text-caption text-txt-muted">
                          · {p.notas}
                        </span>
                      )}
                    </div>
                    <IconButton
                      size="sm"
                      variant="danger"
                      aria-label="Eliminar abono"
                      onClick={() => setPayToDelete(p)}
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </IconButton>
                  </div>
                ))}
              </div>
            )}

            <form
              onSubmit={handlePaySubmit}
              className="grid grid-cols-1 sm:grid-cols-12 gap-2 items-end pt-2 border-t border-brand-light"
            >
              <Field label="Nuevo abono (COP)" htmlFor="pay-monto" className="sm:col-span-3">
                <NumberInput
                  id="pay-monto"
                  value={monto}
                  onValueChange={setMonto}
                  placeholder={
                    order.saldo_pendiente_cop > 0
                      ? String(order.saldo_pendiente_cop)
                      : "0"
                  }
                />
              </Field>
              <Field label="Método" htmlFor="pay-met" className="sm:col-span-3">
                <Select
                  id="pay-met"
                  value={metodo}
                  onChange={(e) => setMetodo(e.target.value as PaymentMethod)}
                >
                  <option value="nequi">Nequi</option>
                  <option value="daviplata">Daviplata</option>
                  <option value="efectivo">Efectivo</option>
                  <option value="transferencia">Transferencia</option>
                  <option value="otro">Otro</option>
                </Select>
              </Field>
              <Field label="Referencia / nota" htmlFor="pay-ref" className="sm:col-span-4">
                <Input
                  id="pay-ref"
                  value={referencia}
                  onChange={(e) => setReferencia(e.target.value)}
                  placeholder="Comprobante o nota..."
                />
              </Field>
              <div className="sm:col-span-2">
                <Button
                  type="submit"
                  fullWidth
                  icon={<Plus className="w-4 h-4" />}
                  loading={addingPay}
                >
                  Abonar
                </Button>
              </div>
            </form>
          </div>
        </div>
      </Modal>

      <ConfirmDialog
        open={Boolean(payToDelete)}
        title="Eliminar abono"
        message={
          <>
            ¿Eliminar el abono de{" "}
            <strong>{formatCOP(payToDelete?.monto_cop)}</strong>? El saldo
            pendiente se recalculará automáticamente.
          </>
        }
        onConfirm={async () => {
          if (payToDelete) {
            await onDeletePayment(order.id, payToDelete.id);
            setPayToDelete(null);
          }
        }}
        onCancel={() => setPayToDelete(null)}
      />
    </>
  );
}
