# Sistema de Diseño — Dolce Delizia

Referencia de tokens, tipografía, componentes y reglas visuales del frontend (`Wails + React 19 + Tailwind v4`).

Las capturas de referencia visual originales están en [docs/references/](./references/).

## 1. Filosofía y Paleta

- **Protagonista:** Lavanda / Morado (`brand-*`).
- **Sub-tonos pastel de contraste:**
  - **Crema / Mantequilla (`accent-*`):** calidez, pasos, ingredientes en unidades, completadas.
  - **Menta / Pistacho (`mint-*`):** frescura, ingredientes directos, métricas completadas.
  - **Azul cielo / Arándano (`sky-*`):** producción activa, sub-recetas, líquidos (`ml`).
  - **Frambuesa (`berry-*`):** rellenos, corazones y notas dulces.
- **Estados con personalidad:** `success` (menta vibrante), `warning` (miel), `danger` (frambuesa carmín) e `info` (azul arándano), cada uno con token de texto, fondo y borde (`*-bg`, `*-border`).
- **Modo oscuro:** fondo ciruela profundo (`#140f1c`), superficies `#1e1729` y modales `#261d34` (`bg-surface-elevated`). Prohibido usar `bg-white` o `neutral-*` en vistas/componentes.

## 2. Arquitectura CSS (Tailwind v4)

- `src/styles/tokens.css`: variables CSS crudas para `:root` y `.dark`.
- `src/styles/theme.css`: mapeo `@theme inline` a utilidades Tailwind (`bg-app`, `bg-surface`, `bg-surface-elevated`, `brand-*`, `accent-*`, `mint-*`, `sky-*`, `berry-*`, `text-txt-*`, `rounded-card`, `shadow-soft`, etc.).
- `src/style.css`: `@custom-variant dark`, fondo ambiental radial pastel, foco visible (`:focus-visible`), `prefers-reduced-motion` y utilidades (`.bg-sidebar-gradient`, `.bg-brand-gradient`, `.bg-hero-mesh`, `.hover-lift`, `.skeleton`).

## 3. Tipografía (empaquetada offline con Fontsource)

| Uso | Familia | Clase |
|---|---|---|
| Marca ("Dolce Delizia ♡") | Dancing Script | `font-brand` (solo logo, hero y CTA) |
| Títulos | Outfit Variable | `font-heading` (`text-title`, `text-h1`, `text-h2`, `text-h3`) |
| Interfaz / Cuerpo | Plus Jakarta Sans Variable | `font-body` (`text-body`, `text-small`, `text-caption`) |

## 4. Componentes (`src/components/`)

- **Atoms:** `Button`, `ButtonLink`, `IconButton`, `Badge`, `Field`, `Input`, `Select`, `Textarea`, `Spinner`, `Skeleton`, `Heart`, `Sparkles`, `BotanicalDecor`, `BotanicalBackdrop`.
- **Molecules:** `Card`, `CardHeader`, `StatCard`, `PageHeader`, `Alert`, `EmptyState`, `SearchBar`, `SegmentedControl`, `KeyValueRow`, `ProgressBar`, `Modal`, `ConfirmDialog`, `DataTable`, `RecipeCard`.
- **Organisms:** `SidebarNav`, `TopBar`, `BottomNav`, `HeroBanner`.
- **Templates:** `MainLayout`.
- **Showcase vivo:** navegar a `/#/design` en modo desarrollo.

## 5. Reglas Do / Don't

- **Do:** usar siempre los tokens semánticos y componentes de `src/components`.
- **Do:** incluir `aria-label` en todo `IconButton` y usar `ConfirmDialog` en lugar de `window.confirm()`.
- **Don't:** usar clases `neutral-*`, `bg-white`, `red-*`, `emerald-*`, `amber-*`, `rounded-md` o `rounded-lg` en vistas o componentes.
- **Don't:** colocar decoración floral dentro de tablas o formularios (solo en Hero, sidebar y portadas de receta).
