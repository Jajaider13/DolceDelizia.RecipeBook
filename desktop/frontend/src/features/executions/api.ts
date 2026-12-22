import { apiRequest } from "../../api/client";
import { Execution, FinishExecutionInput, StartExecutionInput } from "./types";

export const executionsApi = {
  list: async (params?: {
    receta_id?: number;
    estado?: string;
    limit?: number;
  }): Promise<Execution[]> => {
    const search = new URLSearchParams();
    if (params?.receta_id) search.set("receta_id", String(params.receta_id));
    if (params?.estado) search.set("estado", params.estado);
    if (params?.limit) search.set("limit", String(params.limit));
    const qs = search.toString() ? `?${search.toString()}` : "";

    const res = await apiRequest<{ data: Execution[] }>(`/executions${qs}`);
    return res.data ?? [];
  },

  getById: (id: number): Promise<Execution> =>
    apiRequest<Execution>(`/executions/${id}`),

  start: (recipeId: number, input: StartExecutionInput): Promise<Execution> =>
    apiRequest<Execution>(`/recipes/${recipeId}/executions`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  finish: (id: number, input: FinishExecutionInput): Promise<Execution> =>
    apiRequest<Execution>(`/executions/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),
};
