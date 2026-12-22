import { useEffect, useRef, useState } from "react";
import { Link, NavLink } from "react-router-dom";
import { Menu, Moon, Settings, Sun, X } from "lucide-react";
import { Heart } from "../atoms/Decor";
import { spaceNav } from "./SidebarNav";
import { cn } from "../../lib/cn";
import { useTheme } from "../../lib/theme";

/** Cabecera compacta visible únicamente en móvil (< md). */
export function TopBar() {
  const { mode, setMode } = useTheme();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  const isDark =
    mode === "dark" ||
    (mode === "system" &&
      typeof window !== "undefined" &&
      window.matchMedia("(prefers-color-scheme: dark)").matches);

  useEffect(() => {
    if (!menuOpen) return;
    const onOutside = (e: MouseEvent) => {
      if (!menuRef.current?.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", onOutside);
    return () => document.removeEventListener("mousedown", onOutside);
  }, [menuOpen]);

  return (
    <header className="md:hidden relative z-30 flex items-center justify-between gap-3 px-4 py-2.5 border-b border-brand-light bg-surface/85 backdrop-blur-md">
      <Link to="/" className="font-brand text-2xl text-brand-700 leading-none">
        Dolce Delizia <Heart className="text-[0.8em] text-heart align-middle" />
      </Link>

      <div ref={menuRef} className="flex items-center gap-1">
        <button
          type="button"
          onClick={() => setMode(isDark ? "light" : "dark")}
          aria-label={isDark ? "Cambiar a modo claro" : "Cambiar a modo oscuro"}
          className="flex items-center justify-center w-9 h-9 rounded-control text-txt-muted hover:bg-brand-100 hover:text-brand-700 transition-colors cursor-pointer"
        >
          {isDark ? (
            <Sun className="w-4 h-4 text-accent-500" />
          ) : (
            <Moon className="w-4 h-4" />
          )}
        </button>
        <Link
          to="/settings"
          aria-label="Configuración"
          className="flex items-center justify-center w-9 h-9 rounded-control text-txt-muted hover:bg-brand-100 hover:text-brand-700 transition-colors"
        >
          <Settings className="w-4 h-4" />
        </Link>
        <button
          type="button"
          aria-label={menuOpen ? "Cerrar menú" : "Abrir más secciones"}
          aria-expanded={menuOpen}
          onClick={() => setMenuOpen((v) => !v)}
          className="flex items-center justify-center w-9 h-9 rounded-control text-txt-muted hover:bg-brand-100 hover:text-brand-700 transition-colors cursor-pointer"
        >
          {menuOpen ? <X className="w-4 h-4" /> : <Menu className="w-4 h-4" />}
        </button>

        {menuOpen && (
          <nav
            aria-label="Mi espacio"
            className="absolute right-4 top-full mt-2 w-56 rounded-card border border-brand-medium/50 bg-surface-elevated p-2 shadow-soft space-y-1"
          >
            {spaceNav.map(({ to, label, icon: Icon }) => (
              <NavLink
                key={to}
                to={to}
                onClick={() => setMenuOpen(false)}
                className={({ isActive }) =>
                  cn(
                    "flex items-center gap-2.5 rounded-control px-3 py-2 text-small font-medium transition-colors",
                    isActive
                      ? "bg-brand-100 text-brand-700"
                      : "text-txt-main hover:bg-brand-50",
                  )
                }
              >
                <Icon className="w-4 h-4 shrink-0" aria-hidden />
                {label}
              </NavLink>
            ))}
          </nav>
        )}
      </div>
    </header>
  );
}
