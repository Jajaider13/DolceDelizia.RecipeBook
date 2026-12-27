import { useEffect, useState } from "react";
import { Link, Outlet } from "react-router-dom";
import { Sparkles, X } from "lucide-react";
import { SidebarNav } from "../organisms/SidebarNav";
import { TopBar } from "../organisms/TopBar";
import { BottomNav } from "../organisms/BottomNav";
import { BotanicalBackdrop } from "../atoms/Decor";
import { IconButton } from "../atoms/Button";
import { updaterApi, type UpdateStatus } from "../../features/settings/updaterApi";

export function MainLayout() {
  const [updateInfo, setUpdateInfo] = useState<UpdateStatus | null>(null);
  const [dismissed, setDismissed] = useState(false);

  useEffect(() => {
    let cancelled = false;
    updaterApi
      .check()
      .then((status) => {
        if (!cancelled && status.update_available) {
          setUpdateInfo(status);
        }
      })
      .catch(() => {
        // Silencioso: la app es 100% offline-first.
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <div className="relative flex h-screen text-txt-main overflow-hidden">
      <BotanicalBackdrop />

      <div className="relative z-10 flex w-full h-full">
        <SidebarNav />
        <div className="flex flex-1 min-w-0 flex-col">
          <TopBar />
          <main className="flex-1 overflow-y-auto px-5 py-6 md:px-8 md:py-7 lg:px-10 lg:py-8 pb-24 md:pb-8">
            <div className="mx-auto w-full max-w-[1600px]">
              {updateInfo && !dismissed && (
                <div className="mb-5 px-4 py-2.5 rounded-control bg-brand-soft border border-brand-light flex flex-wrap items-center justify-between gap-3 text-small">
                  <div className="flex items-center gap-2 text-txt-main">
                    <Sparkles className="w-4 h-4 text-brand-700 shrink-0" />
                    <span>
                      Nueva versión{" "}
                      <strong className="font-mono">
                        v{updateInfo.latest_version}
                      </strong>{" "}
                      disponible.
                    </span>
                    <Link
                      to="/settings"
                      className="font-semibold text-brand-700 hover:underline"
                    >
                      Actualizar en Configuración →
                    </Link>
                  </div>
                  <IconButton
                    aria-label="Ocultar aviso de actualización"
                    variant="ghost"
                    onClick={() => setDismissed(true)}
                  >
                    <X className="w-4 h-4" />
                  </IconButton>
                </div>
              )}
              <Outlet />
            </div>
          </main>
        </div>
      </div>

      <BottomNav />
    </div>
  );
}
