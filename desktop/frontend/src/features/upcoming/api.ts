import { apiRequest } from "../../api/client";
import type {
  CreateUpcomingInput,
  UpcomingCreation,
  UpdateUpcomingInput,
} from "./types";

export const upcomingApi = {
  list: async (params?: {
    estado?: string;
    q?: string;
  }): Promise<UpcomingCreation[]> => {
    const sp = new URLSearchParams();
    if (params?.estado) sp.set("estado", params.estado);
    if (params?.q) sp.set("q", params.q);
    const qs = sp.toString();
    const res = await apiRequest<{ data: UpcomingCreation[] }>(
      `/upcoming${qs ? `?${qs}` : ""}`,
    );
    return res.data ?? [];
  },

  create: (input: CreateUpcomingInput): Promise<UpcomingCreation> =>
    apiRequest<UpcomingCreation>("/upcoming", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  update: (
    id: number,
    input: UpdateUpcomingInput,
  ): Promise<UpcomingCreation> =>
    apiRequest<UpcomingCreation>(`/upcoming/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/upcoming/${id}`, {
      method: "DELETE",
    }),
};
