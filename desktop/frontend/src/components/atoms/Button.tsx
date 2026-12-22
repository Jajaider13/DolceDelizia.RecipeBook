import type { ButtonHTMLAttributes, ReactNode } from "react";
import { Link, type LinkProps } from "react-router-dom";
import { LoaderCircle } from "lucide-react";
import { cn } from "../../lib/cn";

export type ButtonVariant =
  | "primary"
  | "secondary"
  | "ghost"
  | "accent"
  | "mint"
  | "success"
  | "danger"
  | "danger-outline";
export type ButtonSize = "sm" | "md";

const base =
  "inline-flex items-center justify-center gap-2 rounded-control font-medium transition-all duration-150 ease-snappy disabled:opacity-50 disabled:pointer-events-none cursor-pointer select-none whitespace-nowrap active:scale-[0.98]";

const variants: Record<ButtonVariant, string> = {
  primary: "bg-brand-gradient text-white shadow-brand hover:brightness-110",
  secondary:
    "bg-surface text-brand-700 border border-brand-medium hover:bg-brand-50 dark:bg-brand-100/80 dark:border-brand-300/75 dark:text-brand-700 dark:hover:bg-brand-200/80",
  ghost: "bg-transparent text-txt-muted hover:bg-brand-50 hover:text-txt-main",
  accent:
    "bg-accent-200 text-accent-700 border border-accent-300/70 hover:bg-accent-300/80 dark:bg-accent-200/90 dark:border-accent-300 dark:text-accent-700",
  mint: "bg-mint-100 text-mint-700 border border-mint-300/70 hover:bg-mint-200/80 dark:bg-mint-200/80 dark:border-mint-300 dark:text-mint-700",
  success:
    "bg-success text-white hover:brightness-105 shadow-card dark:bg-linear-to-r dark:from-[#22c55e] dark:to-[#10b981] dark:text-[#072617] dark:font-semibold dark:shadow-[0_4px_18px_rgba(52,211,153,0.4)]",
  danger:
    "bg-danger text-white hover:brightness-105 shadow-card dark:bg-linear-to-r dark:from-[#fb7185] dark:to-[#e11d48] dark:text-white dark:shadow-[0_4px_18px_rgba(251,113,133,0.4)]",
  "danger-outline":
    "bg-danger-bg text-danger border border-danger-border hover:brightness-95",
};

const sizes: Record<ButtonSize, string> = {
  sm: "h-8 px-3 text-caption",
  md: "h-10 px-4 text-small",
};

export function buttonClasses(
  variant: ButtonVariant = "primary",
  size: ButtonSize = "md",
  fullWidth = false,
  className = "",
) {
  return cn(base, variants[variant], sizes[size], fullWidth && "w-full", className);
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  icon?: ReactNode;
  loading?: boolean;
  fullWidth?: boolean;
}

export function Button({
  variant = "primary",
  size = "md",
  icon,
  loading = false,
  fullWidth = false,
  className,
  children,
  disabled,
  type = "button",
  ...rest
}: ButtonProps) {
  return (
    <button
      type={type}
      disabled={disabled || loading}
      className={buttonClasses(variant, size, fullWidth, className)}
      {...rest}
    >
      {loading ? <LoaderCircle className="w-4 h-4 animate-spin" aria-hidden /> : icon}
      {children}
    </button>
  );
}

interface ButtonLinkProps extends LinkProps {
  variant?: ButtonVariant;
  size?: ButtonSize;
  icon?: ReactNode;
  fullWidth?: boolean;
}

export function ButtonLink({
  variant = "primary",
  size = "md",
  icon,
  fullWidth,
  className,
  children,
  ...rest
}: ButtonLinkProps) {
  return (
    <Link className={buttonClasses(variant, size, fullWidth, className)} {...rest}>
      {icon}
      {children}
    </Link>
  );
}

interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  "aria-label": string;
  variant?: "ghost" | "secondary" | "primary" | "danger";
  size?: ButtonSize;
}

export function IconButton({
  variant = "ghost",
  size = "md",
  className,
  type = "button",
  children,
  ...rest
}: IconButtonProps) {
  const v: Record<string, string> = {
    ghost: "text-txt-muted hover:bg-brand-100 hover:text-brand-700",
    secondary: "bg-surface border border-brand-light text-brand-700 hover:bg-brand-50",
    primary: "bg-brand-gradient text-white shadow-brand hover:brightness-110",
    danger: "text-txt-muted hover:bg-danger-bg hover:text-danger",
  };
  return (
    <button
      type={type}
      className={cn(
        "inline-flex items-center justify-center rounded-control transition-all duration-150 ease-snappy cursor-pointer disabled:opacity-50",
        size === "sm" ? "w-8 h-8" : "w-10 h-10",
        v[variant],
        className,
      )}
      {...rest}
    >
      {children}
    </button>
  );
}
