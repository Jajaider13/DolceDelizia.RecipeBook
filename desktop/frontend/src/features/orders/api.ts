import { apiRequest } from "../../api/client";
import type {
  AddPaymentInput,
  Order,
  OrderStatus,
  SaveOrderInput,
} from "./types";

export const ordersApi = {
  list: async (params?: {
    estado?: string;
    from?: string;
    to?: string;
    q?: string;
  }): Promise<Order[]> => {
    const qs = new URLSearchParams();
    if (params?.estado) qs.set("estado", params.estado);
    if (params?.from) qs.set("from", params.from);
    if (params?.to) qs.set("to", params.to);
    if (params?.q) qs.set("q", params.q);
    const suffix = qs.toString() ? `?${qs.toString()}` : "";
    const res = await apiRequest<{ data: Order[] }>(`/orders${suffix}`);
    return res.data ?? [];
  },

  getById: (id: number): Promise<Order> => apiRequest<Order>(`/orders/${id}`),

  create: (input: SaveOrderInput): Promise<Order> =>
    apiRequest<Order>("/orders", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  update: (id: number, input: Partial<SaveOrderInput>): Promise<Order> =>
    apiRequest<Order>(`/orders/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  updateStatus: (id: number, estado: OrderStatus): Promise<Order> =>
    apiRequest<Order>(`/orders/${id}`, {
      method: "PATCH",
      body: JSON.stringify({ estado }),
    }),

  remove: (id: number): Promise<void> =>
    apiRequest<void>(`/orders/${id}`, { method: "DELETE" }),

  addPayment: (orderId: number, input: AddPaymentInput): Promise<Order> =>
    apiRequest<Order>(`/orders/${orderId}/payments`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  deletePayment: (orderId: number, paymentId: number): Promise<Order> =>
    apiRequest<Order>(`/orders/${orderId}/payments/${paymentId}`, {
      method: "DELETE",
    }),

  startItemProduction: (orderId: number, itemId: number): Promise<Order> =>
    apiRequest<Order>(`/orders/${orderId}/items/${itemId}/start-production`, {
      method: "POST",
    }),

  uploadImage: (id: number, file: File): Promise<Order> => {
    const form = new FormData();
    form.append("image", file);
    return apiRequest<Order>(`/orders/${id}/image`, {
      method: "POST",
      body: form,
    });
  },

  deleteImage: (id: number): Promise<Order> =>
    apiRequest<Order>(`/orders/${id}/image`, { method: "DELETE" }),
};
