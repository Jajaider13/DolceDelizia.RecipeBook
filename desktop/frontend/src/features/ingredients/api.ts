import { apiRequest } from "../../api/client";
import {
  CreateIngredientInput,
  Ingredient,
  UpdateIngredientInput,
} from "./types";

export const ingredientsApi = {
  list: async (limit = 200, offset = 0): Promise<Ingredient[]> => {
    const res = await apiRequest<{ data: Ingredient[] }>(
      `/ingredients?limit=${limit}&offset=${offset}`,
    );
    return res.data ?? [];
  },

  getById: (id: number): Promise<Ingredient> =>
    apiRequest<Ingredient>(`/ingredients/${id}`),

  create: (input: CreateIngredientInput): Promise<Ingredient> =>
    apiRequest<Ingredient>("/ingredients", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  update: (id: number, input: UpdateIngredientInput): Promise<Ingredient> =>
    apiRequest<Ingredient>(`/ingredients/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/ingredients/${id}`, {
      method: "DELETE",
    }),
};
