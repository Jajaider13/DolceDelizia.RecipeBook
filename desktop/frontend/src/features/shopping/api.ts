import { apiRequest } from "../../api/client";
import type {
  GenerateShoppingInput,
  PurchaseInput,
  PurchaseResult,
  ShoppingListResult,
} from "./types";

export const shoppingApi = {
  generate: (input: GenerateShoppingInput): Promise<ShoppingListResult> =>
    apiRequest<ShoppingListResult>("/shopping/generate", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  recordPurchase: (input: PurchaseInput): Promise<PurchaseResult> =>
    apiRequest<PurchaseResult>("/shopping/purchase", {
      method: "POST",
      body: JSON.stringify(input),
    }),
};
