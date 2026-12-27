import { apiRequest } from "../../api/client";
import type {
  Client,
  ClientDetail,
  SaveClientInput,
  UpcomingReminder,
} from "./types";

export const clientsApi = {
  list: async (params?: {
    q?: string;
    only_allergies?: boolean;
  }): Promise<Client[]> => {
    const sp = new URLSearchParams();
    if (params?.q) sp.set("q", params.q);
    if (params?.only_allergies) sp.set("only_allergies", "true");
    const qs = sp.toString();
    const res = await apiRequest<{ data: Client[] }>(
      `/clients${qs ? `?${qs}` : ""}`,
    );
    return res.data ?? [];
  },

  getById: (id: number): Promise<ClientDetail> =>
    apiRequest<ClientDetail>(`/clients/${id}`),

  create: (input: SaveClientInput): Promise<Client> =>
    apiRequest<Client>("/clients", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  update: (id: number, input: Partial<SaveClientInput>): Promise<Client> =>
    apiRequest<Client>(`/clients/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/clients/${id}`, { method: "DELETE" }),

  getReminders: async (days = 30): Promise<UpcomingReminder[]> => {
    const res = await apiRequest<{ data: UpcomingReminder[] }>(
      `/clients/reminders?days=${days}`,
    );
    return res.data ?? [];
  },
};
