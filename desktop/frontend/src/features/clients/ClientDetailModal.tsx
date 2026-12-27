import {
  AlertTriangle,
  AtSign,
  Cake,
  ClipboardList,
  Heart,
  MapPin,
  Pencil,
  Phone,
} from "lucide-react";
import { Alert, Badge, Button, Modal } from "../../components";
import { formatCOP } from "../../lib/currency";
import { orderStatusMeta } from "../orders/orderUtils";
import type { OrderStatus } from "../orders/types";
import { formatSpecialDate, specialDateTypeLabel } from "./clientUtils";
import type { ClientDetail } from "./types";

interface Props {
  client: ClientDetail | null;
  onClose: () => void;
  onEdit: (client: ClientDetail) => void;
  onCreateOrder: (client: ClientDetail) => void;
}

export function ClientDetailModal({
  client,
  onClose,
  onEdit,
  onCreateOrder,
}: Props) {
  if (!client) return null;

  return (
    <Modal open={Boolean(client)} onClose={onClose} title={client.nombre} size="lg">
      <div className="space-y-5">
        {client.alergias && (
          <Alert kind="warning">
            <div className="flex items-start gap-2">
              <AlertTriangle className="w-4 h-4 shrink-0 mt-0.5" />
              <span>
                <strong>Alergias / restricciones:</strong> {client.alergias}
              </span>
            </div>
          </Alert>
        )}

        {/* Contacto y métricas */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div className="p-3.5 rounded-control bg-surface-subtle border border-border space-y-2 text-small">
            <div className="font-semibold text-txt-main">Contacto</div>
            {client.telefono && (
              <div className="flex items-center gap-2 text-txt-muted">
                <Phone className="w-4 h-4 shrink-0" />
                <span>{client.telefono}</span>
              </div>
            )}
            {client.instagram && (
              <div className="flex items-center gap-2 text-txt-muted">
                <AtSign className="w-4 h-4 shrink-0" />
                <span>{client.instagram}</span>
              </div>
            )}
            {client.direccion && (
              <div className="flex items-center gap-2 text-txt-muted">
                <MapPin className="w-4 h-4 shrink-0" />
                <span>{client.direccion}</span>
              </div>
            )}
            {!client.telefono && !client.instagram && !client.direccion && (
              <p className="text-caption text-txt-light">
                Sin datos de contacto registrados.
              </p>
            )}
          </div>

          <div className="p-3.5 rounded-control bg-surface-subtle border border-border space-y-2 text-small">
            <div className="font-semibold text-txt-main">Resumen de compras</div>
            <div className="flex items-center justify-between">
              <span className="text-txt-muted">Pedidos activos / completados:</span>
              <span className="font-mono font-semibold text-txt-main">
                {client.total_pedidos}
              </span>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-txt-muted">Total comprado:</span>
              <span className="font-mono font-semibold text-brand-700">
                {formatCOP(client.total_comprado_cop)}
              </span>
            </div>
            {client.ultimo_pedido_fecha && (
              <div className="flex items-center justify-between">
                <span className="text-txt-muted">Último pedido:</span>
                <span className="text-txt-main">{client.ultimo_pedido_fecha}</span>
              </div>
            )}
          </div>
        </div>

        {client.gustos && (
          <div className="p-3.5 rounded-control bg-surface-subtle border border-border flex items-start gap-2.5 text-small">
            <Heart className="w-4 h-4 text-brand-600 shrink-0 mt-0.5" />
            <div>
              <span className="font-semibold text-txt-main">Gustos favoritos: </span>
              <span className="text-txt-muted">{client.gustos}</span>
            </div>
          </div>
        )}

        {/* Fechas especiales */}
        <div className="space-y-2">
          <div className="flex items-center gap-2 text-small font-semibold text-txt-main">
            <Cake className="w-4 h-4 text-brand-600" />
            <span>Fechas especiales ({client.fechas_especiales.length})</span>
          </div>
          {client.fechas_especiales.length === 0 ? (
            <p className="text-caption text-txt-muted">
              No hay cumpleaños ni fechas especiales guardadas.
            </p>
          ) : (
            <div className="flex flex-wrap gap-2">
              {client.fechas_especiales.map((d, idx) => (
                <Badge key={d.id ?? idx} variant="brand">
                  {d.etiqueta} ({specialDateTypeLabel[d.tipo]}):{" "}
                  {formatSpecialDate(d.mes, d.dia, d.anio)}
                </Badge>
              ))}
            </div>
          )}
        </div>

        {/* Historial de pedidos */}
        <div className="space-y-2">
          <div className="flex items-center gap-2 text-small font-semibold text-txt-main">
            <ClipboardList className="w-4 h-4 text-mint-700" />
            <span>Historial de pedidos ({client.pedidos.length})</span>
          </div>
          {client.pedidos.length === 0 ? (
            <p className="text-caption text-txt-muted">
              Aún no hay pedidos vinculados a este cliente.
            </p>
          ) : (
            <div className="divide-y divide-border rounded-control border border-border max-h-56 overflow-y-auto">
              {client.pedidos.map((ord) => {
                const statusMeta =
                  orderStatusMeta[ord.estado as OrderStatus] ??
                  orderStatusMeta.cotizado;
                return (
                  <div
                    key={ord.id}
                    className="px-3 py-2.5 flex flex-wrap items-center justify-between gap-2 text-small"
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono font-semibold text-txt-main">
                        {ord.codigo}
                      </span>
                      <Badge size="sm" variant={statusMeta.variant}>
                        {statusMeta.label}
                      </Badge>
                      {ord.fecha_entrega && (
                        <span className="text-caption text-txt-muted">
                          Entrega: {ord.fecha_entrega}
                        </span>
                      )}
                      {ord.tematica && (
                        <span className="text-caption text-txt-muted">
                          · {ord.tematica}
                        </span>
                      )}
                    </div>
                    <div className="font-mono tabular-nums text-right">
                      <span className="font-semibold text-txt-main">
                        {formatCOP(ord.total_cop)}
                      </span>
                      {ord.saldo_pendiente_cop > 0 && (
                        <span className="block text-caption text-warning">
                          Saldo: {formatCOP(ord.saldo_pendiente_cop)}
                        </span>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {client.notas && (
          <div className="text-small text-txt-muted">
            <strong className="text-txt-main">Notas:</strong> {client.notas}
          </div>
        )}

        <div className="flex flex-wrap justify-end gap-2 pt-3 border-t border-border">
          <Button
            variant="secondary"
            icon={<Pencil className="w-4 h-4" />}
            onClick={() => onEdit(client)}
          >
            Editar
          </Button>
          <Button
            icon={<ClipboardList className="w-4 h-4" />}
            onClick={() => onCreateOrder(client)}
          >
            Nuevo pedido para este cliente
          </Button>
        </div>
      </div>
    </Modal>
  );
}
