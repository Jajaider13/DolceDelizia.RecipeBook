import { apiRequest } from "../../api/client";
import type {
  CreatePantryInput,
  PantryItem,
  UpdatePantryInput,
} from "./types";

export const pantryApi = {
  list: async (params?: {
    categoria?: string;
    in_stock?: boolean;
    low_stock?: boolean;
    q?: string;
  }): Promise<PantryItem[]> => {
    const sp = new URLSearchParams();
    if (params?.categoria) sp.set("categoria", params.categoria);
    if (params?.in_stock !== undefined) {
      sp.set("in_stock", String(params.in_stock));
    }
    if (params?.low_stock) sp.set("low_stock", "true");
    if (params?.q) sp.set("q", params.q);
    const qs = sp.toString();
    const res = await apiRequest<{ data: PantryItem[] }>(
      `/pantry${qs ? `?${qs}` : ""}`,
    );
    return res.data ?? [];
  },

  create: (input: CreatePantryInput): Promise<PantryItem> =>
    apiRequest<PantryItem>("/pantry", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  update: (id: number, input: UpdatePantryInput): Promise<PantryItem> =>
    apiRequest<PantryItem>(`/pantry/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  adjust: (id: number, delta: number): Promise<PantryItem> =>
    apiRequest<PantryItem>(`/pantry/${id}/adjust`, {
      method: "PATCH",
      body: JSON.stringify({ delta }),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/pantry/${id}`, {
      method: "DELETE",
    }),
};
