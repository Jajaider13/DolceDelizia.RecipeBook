import { apiRequest } from "../../api/client";
import type { UpcomingCreation } from "../upcoming/types";
import type {
  CreateTrendSourceInput,
  TrendItem,
  TrendSource,
  TrendStatus,
} from "./types";

export const trendsApi = {
  status: (): Promise<TrendStatus> => apiRequest<TrendStatus>("/trends/status"),

  sync: (fuenteId?: number): Promise<TrendStatus> => {
    const qs = fuenteId ? `?fuente_id=${fuenteId}` : "";
    return apiRequest<TrendStatus>(`/trends/sync${qs}`, { method: "POST" });
  },

  listItems: async (params?: {
    q?: string;
    categoria?: string;
    tipo?: string;
    fuente_id?: number;
    guardado?: boolean;
    con_receta?: boolean;
    limit?: number;
    offset?: number;
  }): Promise<{ data: TrendItem[]; hasMore: boolean }> => {
    const sp = new URLSearchParams();
    if (params?.q) sp.set("q", params.q);
    if (params?.categoria) sp.set("categoria", params.categoria);
    if (params?.tipo) sp.set("tipo", params.tipo);
    if (params?.fuente_id) sp.set("fuente_id", String(params.fuente_id));
    if (params?.guardado !== undefined) {
      sp.set("guardado", String(params.guardado));
    }
    if (params?.con_receta) sp.set("con_receta", "true");
    if (params?.limit) sp.set("limit", String(params.limit));
    if (params?.offset) sp.set("offset", String(params.offset));
    const qs = sp.toString();
    const res = await apiRequest<{
      data: TrendItem[];
      meta?: { has_more?: boolean };
    }>(`/trends/items${qs ? `?${qs}` : ""}`);
    return {
      data: res.data ?? [],
      hasMore: Boolean(res.meta?.has_more),
    };
  },

  updateItem: (
    id: number,
    patch: { guardado?: boolean; descartado?: boolean },
  ): Promise<TrendItem> =>
    apiRequest<TrendItem>(`/trends/items/${id}`, {
      method: "PATCH",
      body: JSON.stringify(patch),
    }),

  toUpcoming: (id: number): Promise<UpcomingCreation> =>
    apiRequest<UpcomingCreation>(`/trends/items/${id}/to-upcoming`, {
      method: "POST",
    }),

  listSources: async (): Promise<TrendSource[]> => {
    const res = await apiRequest<{ data: TrendSource[] }>("/trends/sources");
    return res.data ?? [];
  },

  createSource: (input: CreateTrendSourceInput): Promise<TrendSource> =>
    apiRequest<TrendSource>("/trends/sources", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  updateSource: (
    id: number,
    patch: { nombre?: string; categoria?: string; idioma?: string; activa?: boolean },
  ): Promise<TrendSource> =>
    apiRequest<TrendSource>(`/trends/sources/${id}`, {
      method: "PATCH",
      body: JSON.stringify(patch),
    }),

  deleteSource: (id: number): Promise<void> =>
    apiRequest<void>(`/trends/sources/${id}`, { method: "DELETE" }),
};
