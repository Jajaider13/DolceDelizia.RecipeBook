import { Link, NavLink } from "react-router-dom";
import {
  BookOpen,
  Calculator,
  CalendarDays,
  Camera,
  CirclePlay,
  ClipboardList,
  Flame,
  House,
  Maximize2,
  Minimize2,
  Moon,
  NotebookPen,
  Package,
  Settings,
  ShoppingCart,
  Sun,
  Users,
  Wallet,
  Wheat,
  type LucideIcon,
} from "lucide-react";
import { Heart } from "../atoms/Decor";
import { cn } from "../../lib/cn";
import { useTheme } from "../../lib/theme";
import { fullscreenShortcut, useFullscreen } from "../../lib/window";

export interface NavEntry {
  to: string;
  label: string;
  icon: LucideIcon;
  end?: boolean;
}

export const mainNav: NavEntry[] = [
  { to: "/", label: "Inicio", icon: House, end: true },
  { to: "/recipes", label: "Mis Recetas", icon: BookOpen },
  { to: "/ingredients", label: "Ingredientes", icon: Wheat },
  { to: "/executions", label: "Producción", icon: CirclePlay },
];

export const spaceNav: NavEntry[] = [
  { to: "/pantry", label: "Mi Despensa", icon: Package },
  { to: "/upcoming", label: "Próximas Creaciones", icon: CalendarDays },
  { to: "/trends", label: "Tendencias", icon: Flame },
  { to: "/notes", label: "Mis Notas", icon: NotebookPen },
  { to: "/photos", label: "Mis Fotos", icon: Camera },
];

const sidebarNav: NavEntry[] = [
  { to: "/", label: "Inicio", icon: House, end: true },
  { to: "/recipes", label: "Mis Recetas", icon: BookOpen },
  { to: "/ingredients", label: "Ingredientes", icon: Wheat },
  { to: "/pantry", label: "Mi Despensa", icon: Package },
  { to: "/executions", label: "Producción", icon: CirclePlay },
  { to: "/costs", label: "Costos", icon: Calculator },
  { to: "/orders", label: "Pedidos", icon: ClipboardList },
  { to: "/clients", label: "Clientes", icon: Users },
  { to: "/shopping", label: "Compras", icon: ShoppingCart },
  { to: "/finance", label: "Finanzas", icon: Wallet },
  { to: "/upcoming", label: "Próximas Creaciones", icon: CalendarDays },
  { to: "/trends", label: "Tendencias", icon: Flame },
  { to: "/notes", label: "Mis Notas", icon: NotebookPen },
  { to: "/photos", label: "Mis Fotos", icon: Camera },
];

const itemBase =
  "flex items-center gap-2.5 rounded-control px-3.5 py-2 text-small font-medium transition-all duration-150";

export function SidebarNav() {
  const { mode, setMode } = useTheme();
  const { isFullscreen, toggle, available } = useFullscreen();

  const isDark =
    mode === "dark" ||
    (mode === "system" &&
      typeof window !== "undefined" &&
      window.matchMedia("(prefers-color-scheme: dark)").matches);

  const toggleTheme = () => setMode(isDark ? "light" : "dark");
  const fsLabel = isFullscreen
    ? "Salir de pantalla completa"
    : "Pantalla completa";

  return (
    <aside className="hidden md:flex w-64 shrink-0 flex-col bg-sidebar-gradient text-on-sidebar relative overflow-hidden dark:border-r dark:border-brand-light">
      <div className="px-5 pt-6 pb-5">
        <Link to="/" className="block font-brand text-[1.85rem] leading-none">
          Dolce Delizia{" "}
          <Heart className="text-[0.75em] align-middle text-[#fde047]" />
        </Link>
      </div>

      <nav aria-label="Principal" className="px-4 space-y-1.5 flex-1 overflow-y-auto">
        {sidebarNav.map(({ to, label, icon: Icon, end }) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            className={({ isActive }) =>
              cn(
                itemBase,
                isActive
                  ? "bg-[var(--sidebar-active-bg)] text-[var(--sidebar-active-text)] shadow-card"
                  : "text-on-sidebar/90 hover:bg-on-sidebar/15",
              )
            }
          >
            <Icon className="w-4 h-4 shrink-0" aria-hidden />
            <span className="truncate">{label}</span>
          </NavLink>
        ))}
      </nav>

      {/* Pie: Configuración + Tema + Pantalla completa */}
      <div className="px-4 pb-5 pt-3 border-t border-on-sidebar/15 flex items-center gap-1.5">
        <NavLink
          to="/settings"
          className={({ isActive }) =>
            cn(
              itemBase,
              "flex-1 min-w-0",
              isActive
                ? "bg-[var(--sidebar-active-bg)] text-[var(--sidebar-active-text)] shadow-card"
                : "text-on-sidebar/90 hover:bg-on-sidebar/15",
            )
          }
        >
          <Settings className="w-4 h-4 shrink-0" aria-hidden />
          <span className="truncate">Configuración</span>
        </NavLink>

        <button
          type="button"
          onClick={toggleTheme}
          aria-label={isDark ? "Cambiar a modo claro" : "Cambiar a modo oscuro"}
          title={isDark ? "Modo claro" : "Modo oscuro"}
          className="flex items-center justify-center w-9 h-9 rounded-control text-on-sidebar/90 hover:bg-on-sidebar/15 transition-colors cursor-pointer shrink-0"
        >
          {isDark ? (
            <Sun className="w-4 h-4 text-[#fde047]" />
          ) : (
            <Moon className="w-4 h-4" />
          )}
        </button>

        {available && (
          <button
            type="button"
            onClick={toggle}
            aria-label={fsLabel}
            title={`${fsLabel} (${fullscreenShortcut})`}
            className="flex items-center justify-center w-9 h-9 rounded-control text-on-sidebar/90 hover:bg-on-sidebar/15 transition-colors cursor-pointer shrink-0"
          >
            {isFullscreen ? (
              <Minimize2 className="w-4 h-4" />
            ) : (
              <Maximize2 className="w-4 h-4" />
            )}
          </button>
        )}
      </div>
    </aside>
  );
}
