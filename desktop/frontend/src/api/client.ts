import { GetApiBaseURL } from "../../wailsjs/go/main/App";

const FALLBACK_ORIGIN =
  (import.meta.env.VITE_API_URL as string | undefined) || "http://127.0.0.1:8080";

let apiOrigin = FALLBACK_ORIGIN;

/**
 * Inicializa el origen de la API local.
 * En la app de escritorio (Wails) consulta el puerto efímero del servidor embebido;
 * en navegador (`npm run dev`) usa `http://127.0.0.1:8080`.
 */
export async function initApi(): Promise<void> {
  if (typeof window === "undefined") return;
  const w = window as unknown as {
    go?: { main?: { App?: { GetApiBaseURL?: () => Promise<string> } } };
  };
  if (!w.go?.main?.App?.GetApiBaseURL) return;

  try {
    const url = await GetApiBaseURL();
    if (url) {
      apiOrigin = url.replace(/\/+$/, "");
    }
  } catch {
    // fallback al origen por defecto
  }
}

export function getApiOrigin(): string {
  return apiOrigin;
}

export function getApiBaseUrl(): string {
  return `${apiOrigin}/api/v1`;
}

export function mediaUrl(path?: string): string {
  if (!path) return "";
  if (
    path.startsWith("http://") ||
    path.startsWith("https://") ||
    path.startsWith("blob:") ||
    path.startsWith("data:")
  ) {
    return path;
  }
  return `${apiOrigin}${path.startsWith("/") ? path : `/${path}`}`;
}

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const isFormData = options.body instanceof FormData;
  const headers: Record<string, string> = {};
  if (!isFormData) {
    headers["Content-Type"] = "application/json";
  }

  const res = await fetch(`${apiOrigin}/api/v1${path}`, {
    ...options,
    headers: {
      ...headers,
      ...(options.headers as Record<string, string> | undefined),
    },
  });

  if (res.status === 204) {
    return undefined as T;
  }

  if (!res.ok) {
    const errData = await res.json().catch(() => null);
    const message = errData?.error || `Error HTTP ${res.status}`;
    throw new ApiError(res.status, message);
  }

  return (await res.json()) as T;
}
