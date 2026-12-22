import type { ReactNode } from "react";
import { AlertTriangle, CircleAlert, CircleCheck, Info } from "lucide-react";
import { BotanicalDecor } from "../atoms/Decor";
import { cn } from "../../lib/cn";

const kinds = {
  danger: {
    cls: "bg-danger-bg text-danger border-danger-border",
    Icon: CircleAlert,
  },
  warning: {
    cls: "bg-warning-bg text-warning border-warning-border",
    Icon: AlertTriangle,
  },
  success: {
    cls: "bg-success-bg text-success border-success-border",
    Icon: CircleCheck,
  },
  info: {
    cls: "bg-info-bg text-info border-info-border",
    Icon: Info,
  },
};

export function Alert({
  kind = "danger",
  children,
  className,
}: {
  kind?: keyof typeof kinds;
  children: ReactNode;
  className?: string;
}) {
  const { cls, Icon } = kinds[kind];
  return (
    <div
      role={kind === "danger" ? "alert" : "status"}
      className={cn(
        "flex items-start gap-2.5 rounded-control border px-3.5 py-2.5 text-small font-medium",
        cls,
        className,
      )}
    >
      <Icon className="w-4 h-4 mt-0.5 shrink-0" aria-hidden />
      <div className="min-w-0">{children}</div>
    </div>
  );
}

export function EmptyState({
  icon,
  title,
  description,
  action,
}: {
  icon?: ReactNode;
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className="relative overflow-hidden rounded-card flex flex-col items-center text-center gap-2 py-9 px-4">
      <BotanicalDecor
        variant="cardBorder"
        className="absolute inset-0 w-full h-full object-cover opacity-35 dark:opacity-30"
      />
      <div className="relative z-10 flex flex-col items-center gap-2">
        {icon && (
          <span className="flex items-center justify-center w-12 h-12 rounded-control bg-brand-100 text-brand-700 [&>svg]:w-6 [&>svg]:h-6 shadow-card">
            {icon}
          </span>
        )}
        <p className="font-heading text-h2">{title}</p>
        {description && <p className="text-small text-txt-muted max-w-sm">{description}</p>}
        {action && <div className="mt-1.5">{action}</div>}
      </div>
    </div>
  );
}
