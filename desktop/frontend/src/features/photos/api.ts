import { apiRequest } from "../../api/client";
import type { Photo, UpdatePhotoInput } from "./types";

export const photosApi = {
  list: async (recetaId?: number): Promise<Photo[]> => {
    const qs = recetaId ? `?receta_id=${recetaId}` : "";
    const res = await apiRequest<{ data: Photo[] }>(`/photos${qs}`);
    return res.data ?? [];
  },

  upload: (
    file: File,
    meta?: { titulo?: string; descripcion?: string; receta_id?: number },
  ): Promise<Photo> => {
    const form = new FormData();
    form.append("image", file);
    if (meta?.titulo?.trim()) form.append("titulo", meta.titulo.trim());
    if (meta?.descripcion?.trim()) {
      form.append("descripcion", meta.descripcion.trim());
    }
    if (meta?.receta_id) form.append("receta_id", String(meta.receta_id));
    return apiRequest<Photo>("/photos", {
      method: "POST",
      body: form,
    });
  },

  update: (id: number, input: UpdatePhotoInput): Promise<Photo> =>
    apiRequest<Photo>(`/photos/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/photos/${id}`, {
      method: "DELETE",
    }),
};
