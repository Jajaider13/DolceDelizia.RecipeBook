import { useCallback, useEffect, useState } from "react";
import {
  WindowFullscreen,
  WindowIsFullscreen,
  WindowUnfullscreen,
} from "../../wailsjs/runtime/runtime";

/** true solo dentro de la app Wails (en `npm run dev` con navegador no existe). */
export const isDesktop =
  typeof window !== "undefined" && "runtime" in window;

export const isMac =
  typeof navigator !== "undefined" && navigator.userAgent.includes("Mac");

/** Atajo visible al usuario según plataforma. */
export const fullscreenShortcut = isMac ? "⌃⌘F" : "F11";

export async function toggleFullscreen(): Promise<void> {
  if (!isDesktop) return;
  if (await WindowIsFullscreen()) {
    WindowUnfullscreen();
  } else {
    WindowFullscreen();
  }
}

export function useFullscreen() {
  const [isFullscreen, setIsFullscreen] = useState(false);

  const refresh = useCallback(async () => {
    if (!isDesktop) return;
    setIsFullscreen(await WindowIsFullscreen());
  }, []);

  const toggle = useCallback(async () => {
    await toggleFullscreen();
    // pequeño margen para que el SO termine la transición
    setTimeout(refresh, 150);
  }, [refresh]);

  useEffect(() => {
    if (!isDesktop) return;
    refresh();
    window.addEventListener("resize", refresh);

    // En macOS lo maneja el menú nativo (⌃⌘F); aquí solo F11 (Windows/Linux).
    const onKey = (e: KeyboardEvent) => {
      if (!isMac && e.key === "F11") {
        e.preventDefault();
        toggle();
      }
    };
    window.addEventListener("keydown", onKey);

    return () => {
      window.removeEventListener("resize", refresh);
      window.removeEventListener("keydown", onKey);
    };
  }, [refresh, toggle]);

  return { isFullscreen, toggle, available: isDesktop };
}
