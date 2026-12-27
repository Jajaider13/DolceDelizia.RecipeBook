import { apiRequest } from "../../api/client";
import type {
  CalculateCostInput,
  CostConfig,
  CostResult,
  ModularCalculateInput,
  ModularCostResult,
  OverviewResponse,
} from "./types";

export const costingApi = {
  getConfig: (): Promise<CostConfig> => apiRequest<CostConfig>("/costs/config"),

  saveConfig: (config: CostConfig): Promise<CostConfig> =>
    apiRequest<CostConfig>("/costs/config", {
      method: "PUT",
      body: JSON.stringify(config),
    }),

  getOverview: (): Promise<OverviewResponse> =>
    apiRequest<OverviewResponse>("/costs/overview"),

  calculateRecipe: (
    recipeId: number,
    input: CalculateCostInput = {},
  ): Promise<CostResult> =>
    apiRequest<CostResult>(`/costs/recipes/${recipeId}/calculate`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  calculateModular: (
    input: ModularCalculateInput,
  ): Promise<ModularCostResult> =>
    apiRequest<ModularCostResult>("/costs/modular/calculate", {
      method: "POST",
      body: JSON.stringify(input),
    }),
};
