import { useEffect, useRef, useState } from "react";
import {
  Archive,
  Download,
  ExternalLink,
  FolderOpen,
  HardDrive,
  Maximize2,
  Monitor,
  Moon,
  RefreshCw,
  Sparkles,
  Sun,
  Upload,
} from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  ConfirmDialog,
  PageHeader,
  SegmentedControl,
} from "../../components";
import { updaterApi, type UpdateStatus } from "./updaterApi";
import { useTheme, type ThemeMode } from "../../lib/theme";
import { fullscreenShortcut, isDesktop, useFullscreen } from "../../lib/window";
import { getApiBaseUrl, getApiOrigin } from "../../api/client";
import {
  GetAppInfo,
  OpenDataFolder,
} from "../../../wailsjs/go/main/App";
import type { main } from "../../../wailsjs/go/models";

interface RestoreSummary {
  tables_restored: number;
  images_restored: number;
  pre_restore_backup_path: string;
}

export function SettingsPage() {
  const { mode, setMode } = useTheme();
  const { isFullscreen, toggle, available } = useFullscreen();
  const [appInfo, setAppInfo] = useState<main.AppInfo | null>(null);
  const [folderError, setFolderError] = useState<string | null>(null);

  const [exporting, setExporting] = useState(false);
  const [restoring, setRestoring] = useState(false);
  const [pendingRestoreFile, setPendingRestoreFile] = useState<File | null>(null);
  const [backupError, setBackupError] = useState<string | null>(null);
  const [backupSuccess, setBackupSuccess] = useState<string | null>(null);
  const restoreInputRef = useRef<HTMLInputElement>(null);

  const [updateStatus, setUpdateStatus] = useState<UpdateStatus | null>(null);
  const [checkingUpdate, setCheckingUpdate] = useState(false);
  const [applyingUpdate, setApplyingUpdate] = useState(false);
  const [confirmUpdateOpen, setConfirmUpdateOpen] = useState(false);
  const [updateError, setUpdateError] = useState<string | null>(null);
  const [updateSuccess, setUpdateSuccess] = useState<string | null>(null);

  const handleCheckUpdate = async () => {
    setCheckingUpdate(true);
    setUpdateError(null);
    setUpdateSuccess(null);
    try {
      const status = await updaterApi.check();
      setUpdateStatus(status);
    } catch (err) {
      setUpdateError(
        err instanceof Error ? err.message : "No se pudo verificar actualizaciones",
      );
    } finally {
      setCheckingUpdate(false);
    }
  };

  const handleApplyUpdate = async () => {
    setApplyingUpdate(true);
    setUpdateError(null);
    setUpdateSuccess(null);
    try {
      const res = await updaterApi.apply();
      setUpdateSuccess(res.message);
      setConfirmUpdateOpen(false);
    } catch (err) {
      setUpdateError(
        err instanceof Error ? err.message : "No se pudo descargar la actualización",
      );
      setConfirmUpdateOpen(false);
    } finally {
      setApplyingUpdate(false);
    }
  };

  useEffect(() => {
    handleCheckUpdate();
  }, []);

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

  const handleExportBackup = async () => {
    setExporting(true);
    setBackupError(null);
    setBackupSuccess(null);
    try {
      const resp = await fetch(`${getApiBaseUrl()}/system/backup`);
      if (!resp.ok) {
        throw new Error("No se pudo generar el respaldo .zip");
      }
      const blob = await resp.blob();
      const disp = resp.headers.get("Content-Disposition") ?? "";
      const match = disp.match(/filename="([^"]+)"/);
      const filename = match?.[1] ?? "dolcedelizia-backup.zip";

      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = filename;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
      setBackupSuccess(`Respaldo descargado: ${filename}`);
    } catch (err) {
      setBackupError(
        err instanceof Error ? err.message : "Error descargando respaldo",
      );
    } finally {
      setExporting(false);
    }
  };

  const handlePickRestoreFile = (file: File | null | undefined) => {
    if (!file) return;
    setBackupError(null);
    setBackupSuccess(null);
    setPendingRestoreFile(file);
    if (restoreInputRef.current) restoreInputRef.current.value = "";
  };

  const handleConfirmRestore = async () => {
    if (!pendingRestoreFile) return;
    setRestoring(true);
    setBackupError(null);
    setBackupSuccess(null);
    try {
      const form = new FormData();
      form.append("backup", pendingRestoreFile);
      const resp = await fetch(`${getApiBaseUrl()}/system/restore`, {
        method: "POST",
        body: form,
      });
      const data = (await resp.json().catch(() => null)) as
        | (RestoreSummary & { error?: string })
        | null;
      if (!resp.ok) {
        throw new Error(data?.error || "No se pudo restaurar el respaldo");
      }
      setBackupSuccess(
        `Respaldo restaurado (${data?.tables_restored ?? 0} tablas y ${data?.images_restored ?? 0} imágenes). Se guardó una copia automática de seguridad antes de restaurar.`,
      );
      setPendingRestoreFile(null);
    } catch (err) {
      setBackupError(
        err instanceof Error ? err.message : "Error restaurando respaldo",
      );
      setPendingRestoreFile(null);
    } finally {
      setRestoring(false);
    }
  };

  return (
    <div className="space-y-6 max-w-3xl">
      <PageHeader
        title="Configuración"
        subtitle="Preferencias, respaldos y almacenamiento local de la aplicación"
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

      <Card className="space-y-4">
        <CardHeader
          title="Actualizaciones de la aplicación"
          icon={<Sparkles />}
          iconTone="default"
          action={
            updateStatus ? (
              <Badge
                variant={
                  updateStatus.update_available
                    ? "brand"
                    : updateStatus.offline
                      ? "subtle"
                      : "mint"
                }
              >
                {updateStatus.update_available
                  ? `Nueva v${updateStatus.latest_version}`
                  : updateStatus.offline
                    ? "Modo offline"
                    : `Al día (v${updateStatus.current_version})`}
              </Badge>
            ) : undefined
          }
        />

        <p className="text-small text-txt-muted">
          Versión instalada:{" "}
          <span className="font-mono font-semibold text-txt-main">
            v{updateStatus?.current_version ?? "2.0.0"}
          </span>
          {updateStatus?.message ? ` · ${updateStatus.message}` : ""}
        </p>

        {updateError && <Alert kind="danger">{updateError}</Alert>}
        {updateSuccess && <Alert kind="success">{updateSuccess}</Alert>}

        {updateStatus?.update_available && updateStatus.release_notes && (
          <div className="p-3 rounded-control bg-surface-subtle border border-border text-small text-txt-muted whitespace-pre-line max-h-40 overflow-y-auto">
            {updateStatus.release_notes}
          </div>
        )}

        <div className="flex flex-wrap items-center gap-2.5">
          <Button
            variant="secondary"
            icon={<RefreshCw className="w-4 h-4" />}
            loading={checkingUpdate}
            onClick={handleCheckUpdate}
          >
            Buscar actualizaciones
          </Button>

          {updateStatus?.update_available && updateStatus.asset_url && (
            <Button
              icon={<Download className="w-4 h-4" />}
              loading={applyingUpdate}
              onClick={() => setConfirmUpdateOpen(true)}
            >
              Descargar e instalar v{updateStatus.latest_version}
            </Button>
          )}

          {updateStatus?.update_available && updateStatus.release_url && (
            <a
              href={updateStatus.release_url}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 text-small text-brand-700 hover:underline px-2 py-1"
            >
              Ver notas en GitHub
              <ExternalLink className="w-3.5 h-3.5" />
            </a>
          )}
        </div>
      </Card>

      <Card className="space-y-4">
        <CardHeader
          title="Respaldo y restauración (.zip)"
          icon={<Archive />}
          iconTone="berry"
        />
        <p className="text-small text-txt-muted">
          Descarga una copia completa de tu base de datos SQLite y todas tus fotos en un único archivo{" "}
          <span className="font-mono text-txt-main">.zip</span> para guardarla en Google Drive o una memoria USB.
        </p>

        {backupError && <Alert kind="danger">{backupError}</Alert>}
        {backupSuccess && <Alert kind="success">{backupSuccess}</Alert>}

        <input
          ref={restoreInputRef}
          type="file"
          accept=".zip,application/zip"
          className="hidden"
          onChange={(e) => handlePickRestoreFile(e.target.files?.[0])}
        />

        <div className="flex flex-wrap items-center gap-2.5">
          <Button
            icon={<Download className="w-4 h-4" />}
            loading={exporting}
            onClick={handleExportBackup}
          >
            Descargar respaldo (.zip)
          </Button>
          <Button
            variant="secondary"
            icon={<Upload className="w-4 h-4" />}
            loading={restoring}
            onClick={() => restoreInputRef.current?.click()}
          >
            Restaurar desde respaldo (.zip)
          </Button>
        </div>
      </Card>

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

      <ConfirmDialog
        open={confirmUpdateOpen}
        title={`Actualizar a v${updateStatus?.latest_version ?? ""}`}
        message={
          <>
            Se descargará el instalador oficial y se verificará su integridad
            (SHA-256). Tus recetas, pedidos, clientes y fotos en SQLite se
            conservan intactos; en Windows la app se cerrará automáticamente
            para ejecutar el instalador.
          </>
        }
        confirmLabel="Descargar e instalar"
        loading={applyingUpdate}
        onConfirm={handleApplyUpdate}
        onCancel={() => setConfirmUpdateOpen(false)}
      />

      <ConfirmDialog
        open={Boolean(pendingRestoreFile)}
        title="Restaurar respaldo"
        message={
          <>
            Se restaurará el archivo <strong>{pendingRestoreFile?.name}</strong> y se reemplazarán los datos actuales. Antes de restaurar se guardará automáticamente una copia de seguridad local.
          </>
        }
        confirmLabel="Restaurar ahora"
        loading={restoring}
        onConfirm={handleConfirmRestore}
        onCancel={() => setPendingRestoreFile(null)}
      />
    </div>
  );
}
