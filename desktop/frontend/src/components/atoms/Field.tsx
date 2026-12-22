import {
  useEffect,
  useRef,
  useState,
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
} from "react";
import { ChevronDown } from "lucide-react";
import { cn } from "../../lib/cn";

const baseField =
  "w-full rounded-control border border-brand-light bg-surface px-3 text-small text-txt-main transition-colors duration-150 ease-snappy focus:border-brand-500 focus:outline-none focus-visible:outline-none focus:ring-2 focus:ring-brand-300/45 disabled:opacity-60";

const singleLine = cn(baseField, "h-10");

export function Input({
  className,
  ...rest
}: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn(singleLine, className)} {...rest} />;
}

interface NumberInputProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, "type" | "value" | "onChange"> {
  value: number | undefined;
  onValueChange: (val: number | undefined) => void;
  allowDecimal?: boolean;
  unstyled?: boolean;
}

export function NumberInput({
  value,
  onValueChange,
  allowDecimal = true,
  unstyled = false,
  className,
  onFocus,
  onBlur,
  ...rest
}: NumberInputProps) {
  const formatVal = (v: number | undefined) =>
    v !== undefined && !Number.isNaN(v) ? String(v) : "";

  const [draft, setDraft] = useState<string>(() => formatVal(value));
  const focusedRef = useRef(false);

  useEffect(() => {
    if (!focusedRef.current) {
      setDraft(formatVal(value));
    }
  }, [value]);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const raw = e.target.value.replace(",", ".");
    const pattern = allowDecimal ? /^\d*\.?\d*$/ : /^\d*$/;
    if (!pattern.test(raw)) return;

    let clean = raw;
    if (clean.length > 1 && clean.startsWith("0") && !clean.startsWith("0.")) {
      clean = clean.replace(/^0+/, "") || "0";
    }

    setDraft(clean);
    if (clean === "" || clean === ".") {
      onValueChange(undefined);
    } else {
      const parsed = Number(clean);
      onValueChange(Number.isNaN(parsed) ? undefined : parsed);
    }
  };

  return (
    <input
      type="text"
      inputMode={allowDecimal ? "decimal" : "numeric"}
      value={draft}
      onChange={handleChange}
      onFocus={(e) => {
        focusedRef.current = true;
        onFocus?.(e);
      }}
      onBlur={(e) => {
        focusedRef.current = false;
        if (draft === "" || draft === ".") {
          setDraft("");
          onValueChange(undefined);
        } else {
          const parsed = Number(draft);
          if (Number.isNaN(parsed)) {
            setDraft("");
            onValueChange(undefined);
          } else {
            setDraft(String(parsed));
            onValueChange(parsed);
          }
        }
        onBlur?.(e);
      }}
      className={unstyled ? className : cn(singleLine, "font-mono", className)}
      {...rest}
    />
  );
}

export function Select({
  className,
  children,
  ...rest
}: SelectHTMLAttributes<HTMLSelectElement>) {
  const hasWidth = className ? /\bw-/.test(className) : false;
  return (
    <div className={cn("relative", !hasWidth && "w-full", className)}>
      <select
        className={cn(singleLine, "appearance-none pr-9 cursor-pointer")}
        {...rest}
      >
        {children}
      </select>
      <ChevronDown
        aria-hidden
        className="w-4 h-4 text-txt-muted pointer-events-none absolute right-3 top-1/2 -translate-y-1/2"
      />
    </div>
  );
}

export function Textarea({
  className,
  ...rest
}: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return (
    <textarea
      className={cn(baseField, "min-h-[76px] py-2.5 resize-y", className)}
      {...rest}
    />
  );
}

interface FieldProps {
  label: string;
  htmlFor?: string;
  hint?: string;
  error?: string;
  children: ReactNode;
  className?: string;
}

export function Field({
  label,
  htmlFor,
  hint,
  error,
  children,
  className,
}: FieldProps) {
  return (
    <div className={cn("space-y-1.5", className)}>
      <label
        htmlFor={htmlFor}
        className="block text-small font-medium text-txt-main"
      >
        {label}
      </label>
      {children}
      {hint && !error && <p className="text-caption text-txt-muted">{hint}</p>}
      {error && <p className="text-caption text-danger">{error}</p>}
    </div>
  );
}
