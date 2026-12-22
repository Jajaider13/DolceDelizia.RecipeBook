import { cn } from "../../lib/cn";

import appCornersLight from "../../assets/images/Siluetas_Light/app-corners-light.webp";
import cardBorderLight from "../../assets/images/Siluetas_Light/card-border-light.webp";
import cardCornerLight from "../../assets/images/Siluetas_Light/card-corner-light.webp";
import hydrangeaLight from "../../assets/images/Siluetas_Light/decor-hydrangea-light.webp";
import patternLight from "../../assets/images/Siluetas_Light/seamless-pattern-light.webp";

import appCornersDark from "../../assets/images/Siluetas_Dark/app-corners-dark.webp";
import cardBorderDark from "../../assets/images/Siluetas_Dark/card-border-dark.webp";
import cardCornerDark from "../../assets/images/Siluetas_Dark/card-corner-dark.webp";
import hydrangeaDark from "../../assets/images/Siluetas_Dark/decor-hydrangea-dark.webp";
import patternDark from "../../assets/images/Siluetas_Dark/seamless-pattern-dark.webp";

export const botanicalAssets = {
  appCorners: { light: appCornersLight, dark: appCornersDark },
  cardBorder: { light: cardBorderLight, dark: cardBorderDark },
  cardCorner: { light: cardCornerLight, dark: cardCornerDark },
  hydrangea: { light: hydrangeaLight, dark: hydrangeaDark },
  pattern: { light: patternLight, dark: patternDark },
} as const;

export type BotanicalVariant = Exclude<keyof typeof botanicalAssets, "pattern">;

/** Ilustración botánica que cambia automáticamente entre Light y Dark. */
export function BotanicalDecor({
  variant,
  className,
}: {
  variant: BotanicalVariant;
  className?: string;
}) {
  const { light, dark } = botanicalAssets[variant];
  return (
    <>
      <img
        src={light}
        alt=""
        aria-hidden
        draggable={false}
        className={cn("pointer-events-none select-none block dark:hidden", className)}
      />
      <img
        src={dark}
        alt=""
        aria-hidden
        draggable={false}
        className={cn("pointer-events-none select-none hidden dark:block", className)}
      />
    </>
  );
}

/** Patrón botánico de fondo repetido (Light / Dark). */
export function BotanicalBackdrop() {
  return (
    <div aria-hidden className="pointer-events-none fixed inset-0 z-0 overflow-hidden">
      {/* Patrón seamless muy sutil */}
      <div
        className="absolute inset-0 block dark:hidden opacity-[0.22]"
        style={{
          backgroundImage: `url(${patternLight})`,
          backgroundSize: "380px 380px",
          backgroundRepeat: "repeat",
        }}
      />
      <div
        className="absolute inset-0 hidden dark:block opacity-[0.22]"
        style={{
          backgroundImage: `url(${patternDark})`,
          backgroundSize: "380px 380px",
          backgroundRepeat: "repeat",
        }}
      />

      {/* Esquinas botánicas enmarcando la aplicación */}
      <BotanicalDecor
        variant="appCorners"
        className="absolute inset-0 w-full h-full object-cover opacity-70 dark:opacity-65"
      />
    </div>
  );
}

/** Corazón decorativo (no semántico). */
export function Heart({ className }: { className?: string }) {
  return (
    <svg
      aria-hidden
      viewBox="0 0 24 24"
      className={cn("inline-block w-[1em] h-[1em] fill-none stroke-current", className)}
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M12 20.5s-7.5-4.6-9.2-9.3C1.7 8 3.5 4.8 6.8 4.8c2 0 3.5 1.1 5.2 3.1 1.7-2 3.2-3.1 5.2-3.1 3.3 0 5.1 3.2 4 6.4-1.7 4.7-9.2 9.3-9.2 9.3Z" />
    </svg>
  );
}

/** Destellos amarillos decorativos. */
export function Sparkles({ className }: { className?: string }) {
  return (
    <svg
      aria-hidden
      viewBox="0 0 40 40"
      className={cn("w-8 h-8 stroke-accent-500", className)}
      fill="none"
      strokeWidth={3}
      strokeLinecap="round"
    >
      <path d="M8 22 L16 18" />
      <path d="M10 10 L17 14" />
      <path d="M24 6 L22 15" />
    </svg>
  );
}
