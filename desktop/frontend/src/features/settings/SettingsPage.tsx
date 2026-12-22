import { useEffect, useState } from "react";
import {
  FolderOpen,
  HardDrive,
  Maximize2,
  Monitor,
  Moon,
  Sun,
} from "lucide-react";
import {
  Alert,
  Button,
  Card,
  CardHeader,
  PageHeader,
  SegmentedControl,
} from "../../components";
import { useTheme, type ThemeMode } from "../../lib/theme";
import { fullscreenShortcut, isDesktop, useFullscreen } from "../../lib/window";
import { getApiOrigin } from "../../api/client";
import {
  GetAppInfo,
  OpenDataFolder,
} from "../../../wailsjs/go/main/App";
import type { main } from "../../../wailsjs/go/models";

export function SettingsPage() {
  const { mode, setMode } = useTheme();
  const { isFullscreen, toggle, available } = useFullscreen();
  const [appInfo, setAppInfo] = useState<main.AppInfo | null>(null);
  const [folderError, setFolderError] = useState<string | null>(null);

  useEffect(() => {
    if (!isDesktop) return;
    GetAppInfo()
      .then(setAppInfo)
      .catch(() => setAppInfo(null));
  }, []);

  const handleOpenFolder = async () => {
    setFolderError(null);
    try {
      await OpenDataFolder();
    } catch (err) {
      setFolderError(
        err instanceof Error ? err.message : "No se pudo abrir la carpeta",
      );
    }
  };

  return (
    <div className="space-y-6 max-w-3xl">
      <PageHeader
        title="Configuración"
        subtitle="Preferencias y almacenamiento local de la aplicación"
      />

      <Card>
        <CardHeader title="Apariencia" icon={<Sun />} iconTone="cream" />
        <SegmentedControl<ThemeMode>
          aria-label="Tema"
          value={mode}
          onChange={setMode}
          options={[
            { value: "light", label: <><Sun className="w-4 h-4" /> Claro</> },
            { value: "dark", label: <><Moon className="w-4 h-4" /> Oscuro</> },
            { value: "system", label: <><Monitor className="w-4 h-4" /> Sistema</> },
          ]}
        />
      </Card>

      {available && (
        <Card>
          <CardHeader title="Ventana" icon={<Maximize2 />} iconTone="sky" />
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-small font-medium text-txt-main">
                Pantalla completa
              </p>
              <p className="text-caption text-txt-muted">
                Atajo:{" "}
                <kbd className="font-mono rounded-badge bg-surface-subtle border border-brand-light px-1.5 py-0.5">
                  {fullscreenShortcut}
                </kbd>
              </p>
            </div>
            <Button
              variant={isFullscreen ? "secondary" : "primary"}
              onClick={toggle}
            >
              {isFullscreen ? "Salir" : "Activar"}
            </Button>
          </div>
        </Card>
      )}

      <Card>
        <CardHeader
          title="Almacenamiento local (100% offline)"
          icon={<HardDrive />}
          iconTone="mint"
          action={
            isDesktop && appInfo?.data_dir ? (
              <Button
                variant="secondary"
                size="sm"
                icon={<FolderOpen className="w-4 h-4" />}
                onClick={handleOpenFolder}
              >
                Abrir carpeta de datos
              </Button>
            ) : undefined
          }
        />

        {folderError && (
          <div className="mb-3">
            <Alert kind="danger">{folderError}</Alert>
          </div>
        )}

        {isDesktop && appInfo?.data_dir ? (
          <dl className="space-y-2.5 text-small">
            <div>
              <dt className="text-caption text-txt-muted">Carpeta de datos</dt>
              <dd className="font-mono text-txt-main break-all">
                {appInfo.data_dir}
              </dd>
            </div>
            <div>
              <dt className="text-caption text-txt-muted">Base de datos SQLite</dt>
              <dd className="font-mono text-txt-main break-all">
                {appInfo.db_path}
              </dd>
            </div>
            <div>
              <dt className="text-caption text-txt-muted">Fotos de recetas</dt>
              <dd className="font-mono text-txt-main break-all">
                {appInfo.images_dir}
              </dd>
            </div>
            <div>
              <dt className="text-caption text-txt-muted">
                Servidor local embebido
              </dt>
              <dd className="font-mono text-txt-main">{appInfo.api_base_url}</dd>
            </div>
          </dl>
        ) : (
          <p className="text-small text-txt-muted">
            API de desarrollo:{" "}
            <span className="font-mono text-txt-main">{getApiOrigin()}</span>
          </p>
        )}
      </Card>
    </div>
  );
}
