import { NavLink, Link } from "react-router-dom";
import { Plus } from "lucide-react";
import { mainNav } from "./SidebarNav";
import { cn } from "../../lib/cn";

export function BottomNav() {
  return (
    <>
      <nav
        aria-label="Principal"
        className="md:hidden fixed bottom-0 inset-x-0 z-30 flex border-t border-brand-light bg-surface/95 backdrop-blur pb-safe"
      >
        {mainNav.map(({ to, label, icon: Icon, end }) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            className={({ isActive }) =>
              cn(
                "flex flex-1 flex-col items-center gap-0.5 py-2 text-caption transition-colors",
                isActive ? "text-brand-700" : "text-txt-muted",
              )
            }
          >
            <Icon className="w-5 h-5" aria-hidden />
            {label.replace("Mis ", "")}
          </NavLink>
        ))}
      </nav>
      <Link
        to="/recipes/new"
        aria-label="Agregar nueva receta"
        className="md:hidden fixed right-4 bottom-20 z-40 flex items-center justify-center w-13 h-13 rounded-card bg-brand-gradient text-white shadow-brand hover:brightness-110 transition-all"
      >
        <Plus className="w-7 h-7" />
      </Link>
    </>
  );
}
