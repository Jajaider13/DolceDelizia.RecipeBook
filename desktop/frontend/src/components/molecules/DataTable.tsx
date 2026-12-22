import type { ReactNode, TdHTMLAttributes } from "react";
import { cn } from "../../lib/cn";
import { Skeleton } from "../atoms/Feedback";

interface DataTableProps {
  headers: { label: string; align?: "left" | "right" }[];
  loading?: boolean;
  isEmpty?: boolean;
  emptyContent?: ReactNode;
  children: ReactNode;
}

export function DataTable({ headers, loading, isEmpty, emptyContent, children }: DataTableProps) {
  return (
    <div className="rounded-card border border-brand-light bg-surface/92 backdrop-blur-xs shadow-card overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full text-small text-left">
          <thead className="bg-brand-50 text-txt-muted">
            <tr>
              {headers.map((h) => (
                <th
                  key={h.label}
                  scope="col"
                  className={cn(
                    "px-5 py-3.5 font-medium font-heading",
                    h.align === "right" && "text-right",
                  )}
                >
                  {h.label}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-brand-light">
            {loading ? (
              [0, 1, 2].map((i) => (
                <tr key={i}>
                  <td colSpan={headers.length} className="px-4 py-3">
                    <Skeleton className="h-6 w-full" />
                  </td>
                </tr>
              ))
            ) : isEmpty ? (
              <tr>
                <td colSpan={headers.length}>{emptyContent}</td>
              </tr>
            ) : (
              children
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export function Tr({ children }: { children: ReactNode }) {
  return <tr className="transition-colors hover:bg-brand-50">{children}</tr>;
}

export function Td({ className, ...rest }: TdHTMLAttributes<HTMLTableCellElement>) {
  return <td className={cn("px-5 py-3.5 align-middle", className)} {...rest} />;
}
