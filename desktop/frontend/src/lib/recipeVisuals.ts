import {
  Cake,
  CakeSlice,
  Cookie,
  CupSoda,
  Croissant,
  IceCreamBowl,
  UtensilsCrossed,
  type LucideIcon,
} from "lucide-react";
import type { BadgeVariant } from "../components/atoms/Badge";

export interface RecipeVisual {
  icon: LucideIcon;
  gradient: string;
  iconColor: string;
  badge: BadgeVariant;
}

/** Icono y paleta pastel según clasificación (da vida y contraste sin fotos). */
export function recipeVisual(clasificacion: string): RecipeVisual {
  const c = clasificacion.toLowerCase();
  if (c.includes("pasteler") || c.includes("cake") || c.includes("torta")) {
    return {
      icon: Cake,
      gradient:
        "from-brand-100 via-berry-50 to-accent-100 dark:from-brand-200/70 dark:via-berry-100/70 dark:to-brand-100/80",
      iconColor: "text-brand-600 dark:text-brand-700",
      badge: "brand",
    };
  }
  if (c.includes("panader") || c.includes("masa")) {
    return {
      icon: Croissant,
      gradient:
        "from-accent-100 via-accent-50 to-brand-100 dark:from-accent-200/75 dark:via-accent-100/80 dark:to-brand-200/60",
      iconColor: "text-accent-700",
      badge: "accent",
    };
  }
  if (c.includes("relleno")) {
    return {
      icon: CakeSlice,
      gradient:
        "from-berry-100 via-berry-50 to-brand-100 dark:from-berry-200/75 dark:via-berry-100/75 dark:to-brand-200/60",
      iconColor: "text-berry-700",
      badge: "berry",
    };
  }
  if (c.includes("cobertura")) {
    return {
      icon: IceCreamBowl,
      gradient:
        "from-sky-100 via-sky-50 to-brand-100 dark:from-sky-200/75 dark:via-sky-100/80 dark:to-brand-200/60",
      iconColor: "text-sky-700",
      badge: "sky",
    };
  }
  if (c.includes("galleta") || c.includes("cookie")) {
    return {
      icon: Cookie,
      gradient:
        "from-accent-100 via-mint-50 to-accent-50 dark:from-accent-200/75 dark:via-mint-100/75 dark:to-accent-100/75",
      iconColor: "text-accent-700",
      badge: "accent",
    };
  }
  if (c.includes("smoothie") || c.includes("bebida") || c.includes("frio") || c.includes("frío")) {
    return {
      icon: CupSoda,
      gradient:
        "from-mint-100 via-sky-50 to-brand-100 dark:from-mint-200/75 dark:via-sky-200/65 dark:to-brand-200/60",
      iconColor: "text-mint-700",
      badge: "mint",
    };
  }
  return {
    icon: UtensilsCrossed,
    gradient:
      "from-brand-100 via-mint-50 to-sky-100 dark:from-brand-200/75 dark:via-mint-200/60 dark:to-sky-200/65",
    iconColor: "text-brand-600 dark:text-brand-700",
    badge: "brand",
  };
}

export function recipeIcon(clasificacion: string): LucideIcon {
  return recipeVisual(clasificacion).icon;
}
