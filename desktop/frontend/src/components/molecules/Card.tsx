import type { ElementType, ReactNode } from "react";
import { Link } from "react-router-dom";
import { ArrowRight } from "lucide-react";
import { cn } from "../../lib/cn";

export type CardTone = "default" | "tint" | "cream" | "mint" | "sky" | "berry";

const tones: Record<CardTone, string> = {
  default: "bg-surface/92 backdrop-blur-xs border-brand-light",
  tint: "bg-surface-tint/92 backdrop-blur-xs border-brand-200 dark:border-brand-300/50",
  cream: "bg-accent-50/92 backdrop-blur-xs border-accent-200 dark:border-accent-300/50",
  mint: "bg-mint-50/92 backdrop-blur-xs border-mint-200 dark:border-mint-300/50",
  sky: "bg-sky-50/92 backdrop-blur-xs border-sky-200 dark:border-sky-300/50",
  berry: "bg-berry-50/92 backdrop-blur-xs border-berry-200 dark:border-berry-300/50",
};

const iconBg: Record<CardTone, string> = {
  default: "bg-brand-100 text-brand-700 dark:bg-brand-300/25",
  tint: "bg-brand-200 text-brand-900 dark:bg-brand-300/30 dark:text-brand-700",
  cream: "bg-accent-100 text-accent-700 dark:bg-accent-300/25",
  mint: "bg-mint-100 text-mint-700 dark:bg-mint-300/25",
  sky: "bg-sky-100 text-sky-700 dark:bg-sky-300/25",
  berry: "bg-berry-100 text-berry-700 dark:bg-berry-300/25",
};

interface CardProps {
  children: ReactNode;
  tone?: CardTone;
  className?: string;
  padded?: boolean;
  as?: ElementType;
}

export function Card({
  children,
  tone = "default",
  className,
  padded = true,
  as: Tag = "section",
}: CardProps) {
  return (
    <Tag
      className={cn(
        "rounded-card border shadow-card",
        tones[tone],
        padded && "p-5",
        className,
      )}
    >
      {children}
    </Tag>
  );
}

interface CardHeaderProps {
  title: string;
  icon?: ReactNode;
  iconTone?: CardTone;
  actionLabel?: string;
  actionTo?: string;
  action?: ReactNode;
}

export function CardHeader({
  title,
  icon,
  iconTone = "default",
  actionLabel,
  actionTo,
  action,
}: CardHeaderProps) {
  return (
    <div className="flex items-center justify-between gap-3 mb-4">
      <div className="flex items-center gap-2.5 min-w-0">
        {icon && (
          <span
            className={cn(
              "flex items-center justify-center w-8 h-8 shrink-0 rounded-control [&>svg]:w-4 [&>svg]:h-4",
              iconBg[iconTone],
            )}
          >
            {icon}
          </span>
        )}
        <h2 className="font-heading text-h2 truncate">{title}</h2>
      </div>
      {action}
      {actionTo && (
        <Link
          to={actionTo}
          className="inline-flex items-center gap-1 text-caption text-brand-700 hover:underline shrink-0"
        >
          {actionLabel ?? "Ver todas"}
          <ArrowRight className="w-3.5 h-3.5" aria-hidden />
        </Link>
      )}
    </div>
  );
}
