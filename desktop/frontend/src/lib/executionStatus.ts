import type { ExecutionStatus } from "../features/executions/types";

export const executionStatusMeta: Record<
  ExecutionStatus,
  { label: string; variant: "warning" | "success" | "subtle" }
> = {
  in_progress: { label: "En progreso", variant: "warning" },
  completed: { label: "Completada", variant: "success" },
  cancelled: { label: "Cancelada", variant: "subtle" },
};
