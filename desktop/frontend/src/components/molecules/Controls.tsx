import type { InputHTMLAttributes, ReactNode } from "react";
import { Search } from "lucide-react";
import { cn } from "../../lib/cn";

export function SearchBar({
  className,
  ...rest
}: Omit<InputHTMLAttributes<HTMLInputElement>, "type">) {
  return (
    <div className={cn("relative", className)}>
      <Search
        className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-txt-light pointer-events-none"
        aria-hidden
      />
      <input
        type="search"
        className="w-full h-10 rounded-control border border-brand-light bg-surface pl-10 pr-4 text-small text-txt-main focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-300/45 transition-colors"
        {...rest}
      />
    </div>
  );
}

interface SegmentedProps<T extends string> {
  value: T;
  onChange: (v: T) => void;
  options: { value: T; label: ReactNode }[];
  className?: string;
  "aria-label"?: string;
}

export function SegmentedControl<T extends string>({
  value,
  onChange,
  options,
  className,
  ...rest
}: SegmentedProps<T>) {
  return (
    <div
      role="radiogroup"
      aria-label={rest["aria-label"]}
      className={cn(
        "inline-flex h-10 items-center gap-1 rounded-control border border-brand-light bg-surface-subtle/90 p-1",
        className,
      )}
    >
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          role="radio"
          aria-checked={value === o.value}
          onClick={() => onChange(o.value)}
          className={cn(
            "h-full inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-[calc(var(--r-control)-4px)] px-3.5 text-caption transition-all duration-150 cursor-pointer",
            value === o.value
              ? "bg-brand-gradient text-white font-semibold shadow-card"
              : "text-txt-muted hover:text-txt-main hover:bg-surface/60",
          )}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}

export function KeyValueRow({
  label,
  value,
  hint,
  mono = true,
}: {
  label: ReactNode;
  value: ReactNode;
  hint?: ReactNode;
  mono?: boolean;
}) {
  return (
    <li className="flex items-baseline justify-between gap-4 py-2 text-small border-b border-brand-light last:border-0">
      <span className="text-txt-main min-w-0">
        {label}
        {hint && <span className="text-txt-muted text-caption ml-2">{hint}</span>}
      </span>
      <span className={cn("font-medium text-txt-main shrink-0", mono && "font-mono")}>
        {value}
      </span>
    </li>
  );
}

export function ProgressBar({
  value,
  tone = "brand",
  label,
}: {
  value: number; // 0..100
  tone?: "brand" | "accent" | "mint" | "sky" | "success" | "danger";
  label?: string;
}) {
  const colors = {
    brand: "bg-brand-500",
    accent: "bg-accent-500",
    mint: "bg-mint-500",
    sky: "bg-sky-500",
    success: "bg-success",
    danger: "bg-danger",
  };
  const v = Math.max(0, Math.min(100, value));
  return (
    <div
      role="progressbar"
      aria-valuenow={v}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-label={label}
      className="h-2 w-full rounded-pill bg-brand-100 overflow-hidden"
    >
      <div className={cn("h-full rounded-pill", colors[tone])} style={{ width: `${v}%` }} />
    </div>
  );
}
