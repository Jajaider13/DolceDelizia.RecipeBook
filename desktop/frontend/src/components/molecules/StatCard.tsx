import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { ArrowRight } from "lucide-react";
import { cn } from "../../lib/cn";

export type StatTone = "brand" | "cream" | "mint" | "sky";

const styles: Record<StatTone, { card: string; icon: string; arrow: string }> = {
  brand: {
    card: "bg-surface-tint border-brand-200 hover:border-brand-300 dark:border-brand-300/60 dark:hover:border-brand-300",
    icon: "bg-brand-200/70 text-brand-700 dark:bg-brand-300/25 dark:text-brand-700",
    arrow: "bg-brand-600 text-white dark:bg-brand-500 dark:text-[#1b0e2e]",
  },
  cream: {
    card: "bg-accent-100 border-accent-200 hover:border-accent-300 dark:border-accent-300/60 dark:hover:border-accent-300",
    icon: "bg-accent-200/80 text-accent-700 dark:bg-accent-300/25 dark:text-accent-700",
    arrow: "bg-accent-500 text-[#332245] dark:bg-accent-500 dark:text-[#241604]",
  },
  mint: {
    card: "bg-mint-100 border-mint-200 hover:border-mint-300 dark:border-mint-300/60 dark:hover:border-mint-300",
    icon: "bg-mint-200/80 text-mint-700 dark:bg-mint-300/25 dark:text-mint-700",
    arrow: "bg-mint-500 text-white dark:bg-mint-500 dark:text-[#072617]",
  },
  sky: {
    card: "bg-sky-100 border-sky-200 hover:border-sky-300 dark:border-sky-300/60 dark:hover:border-sky-300",
    icon: "bg-sky-200/80 text-sky-700 dark:bg-sky-300/25 dark:text-sky-700",
    arrow: "bg-sky-500 text-white dark:bg-sky-500 dark:text-[#091c36]",
  },
};

interface StatCardProps {
  to: string;
  icon: ReactNode;
  value: ReactNode;
  label: string;
  tone?: StatTone;
}

export function StatCard({ to, icon, value, label, tone = "brand" }: StatCardProps) {
  const s = styles[tone];
  return (
    <Link
      to={to}
      className={cn(
        "hover-lift flex items-center gap-4 rounded-card border px-5 py-4 shadow-card",
        s.card,
      )}
    >
      <span
        className={cn(
          "flex items-center justify-center w-11 h-11 rounded-control shrink-0 [&>svg]:w-6 [&>svg]:h-6 [&>svg]:stroke-[1.75]",
          s.icon,
        )}
      >
        {icon}
      </span>
      <div className="min-w-0 flex-1">
        <p className="font-heading text-title leading-none text-txt-main">{value}</p>
        <p className="text-caption text-txt-muted mt-1 truncate">{label}</p>
      </div>
      <span
        className={cn(
          "flex items-center justify-center w-7 h-7 rounded-control shrink-0",
          s.arrow,
        )}
      >
        <ArrowRight className="w-3.5 h-3.5" aria-hidden />
      </span>
    </Link>
  );
}
