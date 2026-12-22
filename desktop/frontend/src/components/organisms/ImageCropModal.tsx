import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Crop, Move, RotateCcw, ZoomIn, ZoomOut } from "lucide-react";
import { Modal } from "../molecules/Modal";
import { SegmentedControl } from "../molecules/Controls";
import { Alert } from "../molecules/Feedback";
import { Badge } from "../atoms/Badge";
import { Button, IconButton } from "../atoms/Button";

export type AspectPresetKey = "16:10" | "4:3" | "1:1" | "3:4";

interface AspectPreset {
  label: string;
  ratio: number;
  targetW: number;
  targetH: number;
}

const PRESETS: Record<AspectPresetKey, AspectPreset> = {
  "16:10": { label: "Portada 16:10", ratio: 16 / 10, targetW: 1280, targetH: 800 },
  "4:3": { label: "Galería 4:3", ratio: 4 / 3, targetW: 1200, targetH: 900 },
  "1:1": { label: "Cuadrada 1:1", ratio: 1, targetW: 1080, targetH: 1080 },
  "3:4": { label: "Vertical 3:4", ratio: 3 / 4, targetW: 900, targetH: 1200 },
};

const MAX_VIEWPORT_HEIGHT = 340;

interface ImageCropModalProps {
  open: boolean;
  file: File | null;
  defaultPreset?: AspectPresetKey;
  allowAspectChange?: boolean;
  title?: string;
  onCancel: () => void;
  onConfirm: (croppedFile: File) => void;
}

export function ImageCropModal({
  open,
  file,
  defaultPreset = "16:10",
  allowAspectChange = false,
  title = "Ajustar y recortar imagen",
  onCancel,
  onConfirm,
}: ImageCropModalProps) {
  const [presetKey, setPresetKey] = useState<AspectPresetKey>(defaultPreset);
  const [srcUrl, setSrcUrl] = useState<string | null>(null);
  const [natural, setNatural] = useState<{ w: number; h: number } | null>(null);
  const [vp, setVp] = useState<{ w: number; h: number }>({ w: 0, h: 0 });
  const [zoom, setZoom] = useState(1);
  const [offset, setOffset] = useState<{ x: number; y: number }>({ x: 0, y: 0 });
  const [exporting, setExporting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const frameRef = useRef<HTMLDivElement>(null);
  const imgRef = useRef<HTMLImageElement>(null);
  const dragRef = useRef<{
    pointerId: number;
    startX: number;
    startY: number;
    origX: number;
    origY: number;
  } | null>(null);

  const preset = PRESETS[presetKey];

  useEffect(() => {
    if (!open || !file) {
      setSrcUrl(null);
      setNatural(null);
      return;
    }
    setPresetKey(defaultPreset);
    setZoom(1);
    setOffset({ x: 0, y: 0 });
    setError(null);

    const url = URL.createObjectURL(file);
    setSrcUrl(url);
    return () => {
      URL.revokeObjectURL(url);
    };
  }, [open, file, defaultPreset]);

  useEffect(() => {
    if (!open) return;
    const el = frameRef.current;
    if (!el) return;

    const measure = () => {
      const rect = el.getBoundingClientRect();
      if (rect.width > 0 && rect.height > 0) {
        setVp({ w: rect.width, h: rect.height });
      }
    };
    measure();

    const ro = new ResizeObserver(measure);
    ro.observe(el);
    return () => ro.disconnect();
  }, [open, presetKey, srcUrl]);

  const metrics = useMemo(() => {
    if (!natural || vp.w <= 0 || vp.h <= 0) return null;
    const baseScale = Math.max(vp.w / natural.w, vp.h / natural.h);
    const scale = baseScale * zoom;
    const dispW = natural.w * scale;
    const dispH = natural.h * scale;
    const maxX = Math.max(0, (dispW - vp.w) / 2);
    const maxY = Math.max(0, (dispH - vp.h) / 2);

    const sw = Math.min(natural.w, vp.w / scale);
    const sh = Math.min(natural.h, vp.h / scale);
    const downscale = Math.min(1, preset.targetW / sw);
    const outW = Math.max(1, Math.round(sw * downscale));
    const outH = Math.max(1, Math.round(sh * downscale));

    return { scale, dispW, dispH, maxX, maxY, outW, outH };
  }, [natural, vp, zoom, preset.targetW]);

  const clampOffset = useCallback(
    (x: number, y: number) => {
      if (!metrics) return { x: 0, y: 0 };
      return {
        x: Math.max(-metrics.maxX, Math.min(metrics.maxX, x)),
        y: Math.max(-metrics.maxY, Math.min(metrics.maxY, y)),
      };
    },
    [metrics],
  );

  useEffect(() => {
    if (!metrics) return;
    setOffset((prev) => {
      const next = clampOffset(prev.x, prev.y);
      if (next.x === prev.x && next.y === prev.y) return prev;
      return next;
    });
  }, [metrics, clampOffset]);

  const handlePointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!metrics) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    dragRef.current = {
      pointerId: e.pointerId,
      startX: e.clientX,
      startY: e.clientY,
      origX: offset.x,
      origY: offset.y,
    };
  };

  const handlePointerMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!dragRef.current || dragRef.current.pointerId !== e.pointerId) return;
    const dx = e.clientX - dragRef.current.startX;
    const dy = e.clientY - dragRef.current.startY;
    setOffset(clampOffset(dragRef.current.origX + dx, dragRef.current.origY + dy));
  };

  const handlePointerUp = (e: React.PointerEvent<HTMLDivElement>) => {
    if (dragRef.current?.pointerId === e.pointerId) {
      dragRef.current = null;
    }
  };

  const handleWheel = (e: React.WheelEvent<HTMLDivElement>) => {
    e.preventDefault();
    const delta = e.deltaY < 0 ? 0.12 : -0.12;
    setZoom((z) => Math.max(1, Math.min(3, Number((z + delta).toFixed(2)))));
  };

  const handleReset = () => {
    setZoom(1);
    setOffset({ x: 0, y: 0 });
  };

  const handleApply = () => {
    if (!file || !imgRef.current || !natural || !metrics || vp.w <= 0 || vp.h <= 0) {
      return;
    }
    setExporting(true);
    setError(null);

    try {
      const imgLeft = vp.w / 2 - metrics.dispW / 2 + offset.x;
      const imgTop = vp.h / 2 - metrics.dispH / 2 + offset.y;

      const sx = Math.max(0, Math.min(natural.w - 1, (0 - imgLeft) / metrics.scale));
      const sy = Math.max(0, Math.min(natural.h - 1, (0 - imgTop) / metrics.scale));
      const sw = Math.max(1, Math.min(natural.w - sx, vp.w / metrics.scale));
      const sh = Math.max(1, Math.min(natural.h - sy, vp.h / metrics.scale));

      const canvas = document.createElement("canvas");
      canvas.width = metrics.outW;
      canvas.height = metrics.outH;
      const ctx = canvas.getContext("2d");
      if (!ctx) {
        setError("No se pudo inicializar el editor de recorte.");
        setExporting(false);
        return;
      }

      ctx.fillStyle = "#ffffff";
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.imageSmoothingEnabled = true;
      ctx.imageSmoothingQuality = "high";
      ctx.drawImage(
        imgRef.current,
        sx,
        sy,
        sw,
        sh,
        0,
        0,
        canvas.width,
        canvas.height,
      );

      canvas.toBlob(
        (blob) => {
          setExporting(false);
          if (!blob) {
            setError("No se pudo generar la imagen recortada.");
            return;
          }
          const baseName = file.name.replace(/\.[^.]+$/, "") || "imagen";
          const croppedFile = new File([blob], `${baseName}.jpg`, {
            type: "image/jpeg",
          });
          onConfirm(croppedFile);
        },
        "image/jpeg",
        0.88,
      );
    } catch {
      setExporting(false);
      setError("Ocurrió un error al recortar la imagen.");
    }
  };

  return (
    <Modal
      open={open}
      title={title}
      subtitle="Arrastra la imagen para encuadrar y usa el zoom para ajustar cómo se verá"
      onClose={onCancel}
      size="lg"
    >
      <div className="space-y-4">
        {error && <Alert kind="danger">{error}</Alert>}

        {allowAspectChange && (
          <div className="flex justify-center">
            <SegmentedControl<AspectPresetKey>
              aria-label="Proporción de recorte"
              value={presetKey}
              onChange={(next) => {
                setPresetKey(next);
                setZoom(1);
                setOffset({ x: 0, y: 0 });
              }}
              options={[
                { value: "4:3", label: "4:3 Galería" },
                { value: "16:10", label: "16:10 Portada" },
                { value: "1:1", label: "1:1 Cuadrada" },
                { value: "3:4", label: "3:4 Vertical" },
              ]}
            />
          </div>
        )}

        <div className="flex flex-col items-center gap-2 rounded-card border border-brand-light bg-surface-subtle/70 p-4">
          <div
            ref={frameRef}
            onPointerDown={handlePointerDown}
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
            onPointerCancel={handlePointerUp}
            onWheel={handleWheel}
            style={{
              aspectRatio: String(preset.ratio),
              maxWidth: `${Math.round(MAX_VIEWPORT_HEIGHT * preset.ratio)}px`,
            }}
            className="relative w-full overflow-hidden rounded-control border-2 border-brand-500 bg-surface shadow-soft touch-none select-none cursor-grab active:cursor-grabbing"
          >
            {srcUrl && (
              <img
                ref={imgRef}
                src={srcUrl}
                alt="Vista previa de recorte"
                draggable={false}
                onLoad={(e) => {
                  const el = e.currentTarget;
                  setNatural({ w: el.naturalWidth, h: el.naturalHeight });
                }}
                style={
                  metrics
                    ? {
                        width: `${metrics.dispW}px`,
                        height: `${metrics.dispH}px`,
                        maxWidth: "none",
                        transform: `translate(calc(-50% + ${offset.x}px), calc(-50% + ${offset.y}px))`,
                      }
                    : { opacity: 0 }
                }
                className="absolute left-1/2 top-1/2 pointer-events-none select-none"
              />
            )}

            {/* Cuadrícula guía de tercios */}
            <div
              aria-hidden
              className="pointer-events-none absolute inset-0 grid grid-cols-3 grid-rows-3"
            >
              {Array.from({ length: 9 }).map((_, i) => (
                <div
                  key={i}
                  className="border border-brand-100/35"
                />
              ))}
            </div>
          </div>

          <p className="inline-flex items-center gap-1.5 text-caption text-txt-muted">
            <Move className="w-3.5 h-3.5" aria-hidden />
            Arrastra para mover · Rueda o deslizador para acercar
          </p>
        </div>

        {/* Controles de zoom y dimensiones */}
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2 flex-1 min-w-52">
            <IconButton
              size="sm"
              variant="secondary"
              aria-label="Alejar"
              disabled={zoom <= 1}
              onClick={() =>
                setZoom((z) => Math.max(1, Number((z - 0.15).toFixed(2))))
              }
            >
              <ZoomOut className="w-4 h-4" />
            </IconButton>

            <input
              type="range"
              aria-label="Nivel de zoom"
              min={1}
              max={3}
              step={0.02}
              value={zoom}
              onChange={(e) => setZoom(Number(e.target.value))}
              className="flex-1 accent-brand-500 cursor-pointer"
            />

            <IconButton
              size="sm"
              variant="secondary"
              aria-label="Acercar"
              disabled={zoom >= 3}
              onClick={() =>
                setZoom((z) => Math.min(3, Number((z + 0.15).toFixed(2))))
              }
            >
              <ZoomIn className="w-4 h-4" />
            </IconButton>

            <Badge variant="subtle" size="sm" className="font-mono min-w-14">
              {Math.round(zoom * 100)}%
            </Badge>
          </div>

          <Button
            size="sm"
            variant="secondary"
            icon={<RotateCcw className="w-3.5 h-3.5" />}
            onClick={handleReset}
          >
            Centrar
          </Button>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 pt-3 border-t border-brand-light">
          <div className="text-caption text-txt-muted font-mono">
            {natural && metrics ? (
              <>
                Original: {natural.w}×{natural.h} px → Salida:{" "}
                <strong className="text-txt-main">
                  {metrics.outW}×{metrics.outH} px
                </strong>
              </>
            ) : (
              "Cargando imagen..."
            )}
          </div>

          <div className="flex items-center gap-2 ml-auto">
            <Button variant="secondary" onClick={onCancel}>
              Cancelar
            </Button>
            <Button
              variant="primary"
              loading={exporting}
              disabled={!metrics}
              icon={<Crop className="w-4 h-4" />}
              onClick={handleApply}
            >
              Aplicar recorte
            </Button>
          </div>
        </div>
      </div>
    </Modal>
  );
}
