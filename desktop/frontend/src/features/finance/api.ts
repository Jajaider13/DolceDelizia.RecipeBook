import { apiRequest } from "../../api/client";
import type {
  CreateExpenseInput,
  Expense,
  MonthlySummary,
} from "./types";

export const financeApi = {
  getSummary: (month: string): Promise<MonthlySummary> =>
    apiRequest<MonthlySummary>(`/finance/summary?month=${encodeURIComponent(month)}`),

  listExpenses: async (month: string, categoria = ""): Promise<Expense[]> => {
    const qs = new URLSearchParams({ month });
    if (categoria) qs.set("categoria", categoria);
    const res = await apiRequest<{ data: Expense[] }>(
      `/finance/expenses?${qs.toString()}`,
    );
    return res.data ?? [];
  },

  createExpense: (input: CreateExpenseInput): Promise<Expense> =>
    apiRequest<Expense>("/finance/expenses", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  deleteExpense: (id: number): Promise<void> =>
    apiRequest<void>(`/finance/expenses/${id}`, { method: "DELETE" }),
};
