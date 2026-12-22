import type { ReactNode } from "react";
import { cn } from "../../lib/cn";

export type BadgeVariant =
  | "brand"
  | "subtle"
  | "outline"
  | "accent"
  | "mint"
  | "sky"
  | "berry"
  | "success"
  | "warning"
  | "danger"
  | "info";

const variants: Record<BadgeVariant, string> = {
  brand: "bg-brand-100 text-brand-900 border border-brand-200",
  subtle: "bg-surface-subtle text-txt-muted border border-brand-light",
  outline: "border border-brand-medium text-brand-700 bg-transparent",
  accent: "bg-accent-100 text-accent-700 border border-accent-300/70",
  mint: "bg-mint-100 text-mint-700 border border-mint-300/70",
  sky: "bg-sky-100 text-sky-700 border border-sky-300/70",
  berry: "bg-berry-100 text-berry-700 border border-berry-300/70",
  success: "bg-success-bg text-success border border-success-border",
  warning: "bg-warning-bg text-warning border border-warning-border",
  danger: "bg-danger-bg text-danger border border-danger-border",
  info: "bg-info-bg text-info border border-info-border",
};

export type BadgeSize = "sm" | "md";

const sizes: Record<BadgeSize, string> = {
  sm: "h-6 px-2.5 text-caption font-medium leading-none",
  md: "h-7 px-3 text-small font-medium leading-none",
};

interface BadgeProps {
  children: ReactNode;
  variant?: BadgeVariant;
  size?: BadgeSize;
  icon?: ReactNode;
  pulse?: boolean;
  className?: string;
}

export function Badge({
  children,
  variant = "brand",
  size = "md",
  icon,
  pulse,
  className,
}: BadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center justify-center gap-1.5 rounded-badge transition-colors",
        sizes[size],
        variants[variant],
        pulse && "animate-pulse-badge",
        className,
      )}
    >
      {icon && (
        <span className="w-3.5 h-3.5 inline-flex items-center [&>svg]:w-3.5 [&>svg]:h-3.5">
          {icon}
        </span>
      )}
      {children}
    </span>
  );
}
