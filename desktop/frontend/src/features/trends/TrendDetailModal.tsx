import { useState } from "react";
import {
  Bookmark,
  CalendarPlus,
  ExternalLink,
  Pin,
  XCircle,
} from "lucide-react";
import { mediaUrl } from "../../api/client";
import type { TrendItem } from "./types";
import { Alert, Badge, Button, Modal } from "../../components";

interface Props {
  item: TrendItem | null;
  onClose: () => void;
  onToggleSave: (item: TrendItem) => Promise<void>;
  onDiscard: (item: TrendItem) => Promise<void>;
  onSendToUpcoming: (item: TrendItem) => Promise<void>;
}

export function TrendDetailModal({
  item,
  onClose,
  onToggleSave,
  onDiscard,
  onSendToUpcoming,
}: Props) {
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState<string | null>(null);

  if (!item) return null;

  const imgSrc = item.imagen_url ? mediaUrl(item.imagen_url) : "";

  const handleSchedule = async () => {
    setBusy(true);
    setFeedback(null);
    try {
      await onSendToUpcoming(item);
      setFeedback("Agregada a Próximas Creaciones como Idea.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      open={Boolean(item)}
      title={item.titulo}
      subtitle={`Pinterest · ${item.fuente_nombre}`}
      onClose={() => {
        setFeedback(null);
        onClose();
      }}
      size="lg"
    >
      <div className="space-y-4">
        {feedback && <Alert kind="success">{feedback}</Alert>}

        {imgSrc && (
          <div className="overflow-hidden rounded-card border border-brand-light bg-surface-subtle flex items-center justify-center">
            <img
              src={imgSrc}
              alt={item.titulo}
              className="max-h-[55vh] w-full object-contain block"
            />
          </div>
        )}

        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="brand">{item.categoria_label}</Badge>
          <Badge variant="berry" icon={<Pin />}>
            Pinterest
          </Badge>
          {item.imagen_local && (
            <Badge variant="subtle">Imagen guardada local</Badge>
          )}
        </div>

        {item.descripcion && (
          <p className="text-small text-txt-muted whitespace-pre-wrap">
            {item.descripcion}
          </p>
        )}

        <div className="flex flex-wrap items-center justify-between gap-2 pt-3 border-t border-brand-light">
          <div className="flex flex-wrap items-center gap-2">
            <a
              href={item.url_origen}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-control border border-brand-medium bg-surface text-small font-medium text-brand-700 hover:bg-brand-50 transition-colors"
            >
              <ExternalLink className="w-4 h-4" aria-hidden />
              Abrir en Pinterest
            </a>

            <Button
              size="sm"
              variant={item.guardado ? "accent" : "secondary"}
              icon={
                <Bookmark
                  className={`w-4 h-4 ${item.guardado ? "fill-current" : ""}`}
                />
              }
              onClick={() => onToggleSave(item)}
            >
              {item.guardado ? "Guardada" : "Guardar"}
            </Button>

            <Button
              size="sm"
              variant="danger-outline"
              icon={<XCircle className="w-4 h-4" />}
              onClick={async () => {
                await onDiscard(item);
                onClose();
              }}
            >
              Descartar
            </Button>
          </div>

          <Button
            variant="primary"
            loading={busy}
            icon={<CalendarPlus className="w-4 h-4" />}
            onClick={handleSchedule}
          >
            Enviar a Próximas Creaciones
          </Button>
        </div>
      </div>
    </Modal>
  );
}
