import { apiRequest } from "../../api/client";
import type { CreateNoteInput, Note, UpdateNoteInput } from "./types";

export const notesApi = {
  list: async (params?: {
    etiqueta?: string;
    fijada?: boolean;
    receta_id?: number;
    q?: string;
  }): Promise<Note[]> => {
    const sp = new URLSearchParams();
    if (params?.etiqueta) sp.set("etiqueta", params.etiqueta);
    if (params?.fijada !== undefined) sp.set("fijada", String(params.fijada));
    if (params?.receta_id) sp.set("receta_id", String(params.receta_id));
    if (params?.q) sp.set("q", params.q);
    const qs = sp.toString();
    const res = await apiRequest<{ data: Note[] }>(
      `/notes${qs ? `?${qs}` : ""}`,
    );
    return res.data ?? [];
  },

  create: (input: CreateNoteInput): Promise<Note> =>
    apiRequest<Note>("/notes", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  update: (id: number, input: UpdateNoteInput): Promise<Note> =>
    apiRequest<Note>(`/notes/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/notes/${id}`, {
      method: "DELETE",
    }),
};
