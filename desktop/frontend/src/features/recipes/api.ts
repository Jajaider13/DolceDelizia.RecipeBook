import { apiRequest } from "../../api/client";
import type {
  PatchRecipeInput,
  Recipe,
  SaveRecipeInput,
  ScaledRecipe,
  ScaleInput,
} from "./types";

export const recipesApi = {
  list: async (clasificacion = "", favorita?: boolean): Promise<Recipe[]> => {
    const params = new URLSearchParams();
    if (clasificacion) params.set("clasificacion", clasificacion);
    if (favorita === true) params.set("favorita", "true");
    const qs = params.toString();
    const res = await apiRequest<{ data: Recipe[] }>(`/recipes${qs ? `?${qs}` : ""}`);
    return res.data ?? [];
  },

  getById: (id: number): Promise<Recipe> =>
    apiRequest<Recipe>(`/recipes/${id}`),

  create: (input: SaveRecipeInput): Promise<Recipe> =>
    apiRequest<Recipe>("/recipes", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  update: (id: number, input: SaveRecipeInput): Promise<Recipe> =>
    apiRequest<Recipe>(`/recipes/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  patch: (id: number, input: PatchRecipeInput): Promise<Recipe> =>
    apiRequest<Recipe>(`/recipes/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/recipes/${id}`, {
      method: "DELETE",
    }),

  uploadImage: (id: number, file: File): Promise<Recipe> => {
    const form = new FormData();
    form.append("image", file);
    return apiRequest<Recipe>(`/recipes/${id}/image`, {
      method: "POST",
      body: form,
    });
  },

  deleteImage: (id: number): Promise<Recipe> =>
    apiRequest<Recipe>(`/recipes/${id}/image`, {
      method: "DELETE",
    }),

  setFavorite: (id: number, es_favorita: boolean): Promise<Recipe> =>
    apiRequest<Recipe>(`/recipes/${id}/favorite`, {
      method: "PATCH",
      body: JSON.stringify({ es_favorita }),
    }),

  scale: (id: number, input: ScaleInput): Promise<ScaledRecipe> =>
    apiRequest<ScaledRecipe>(`/recipes/${id}/scale`, {
      method: "POST",
      body: JSON.stringify(input),
    }),
};
