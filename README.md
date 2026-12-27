# Dolce Delizia — Recetario, Costos y Gestión de Repostería

Aplicación de escritorio **multiplataforma y 100% offline-first** (Windows y macOS) diseñada para un **emprendimiento real de pastelería y repostería artesanal**. Centraliza el recetario, calcula precios y ganancias reales en **COP**, arma tortas modulares, gestiona pedidos con agenda y abonos, consolida compras, controla despensa, analiza finanzas mensuales y lleva un mini-CRM de clientes — todo empaquetado en un **solo ejecutable autocontenido** sin costos de servidor y sin depender de internet.

---

## Contexto e impacto en el emprendimiento

Con **Dolce Delizia** en uso diario se cubre el ciclo completo del negocio artesanal:
- **Costeo real y rentabilidad en COP:** precios de compra por presentación, historial de precios, mano de obra, servicios (porcentaje o detallado), fondo de crecimiento, margen real sobre precio de venta (`Precio = COT / (1 - sumaPctVenta)`), cotizador para WhatsApp y **Arma tu Torta** para tortas personalizadas por capas.
- **Control de pedidos, clientes y entregas:** agenda de encargos con foto de referencia, abonos por método de pago (`Efectivo`, `Nequi`, `Daviplata`, `Transferencia`), alertas automáticas de alergias al elegir un cliente y recordatorios de cumpleaños/fechas especiales con mensajes listos para WhatsApp.
- **Producción y despensa sin fricción:** escalado recursivo de recetas y sub-recetas, conversor de moldes redondos y multipiso, lista de compras consolidada por paquetes, descuento transaccional de stock y **Modo Paso a Paso** navegable con teclado.
- **Salud financiera y seguridad de datos:** resumen mensual con caja cobrada, gastos, punto de equilibrio, migraciones versionadas con respaldo automático previo (`VACUUM INTO`), exportación/restauración `.zip` en 1 clic y **actualizador integrado** vía GitHub Releases con verificación SHA-256.

---

## Aspectos técnicos destacados

- **Arquitectura autocontenida (Single-Binary):** servidor HTTP **Go 1.26 + Gin** y base de datos **SQLite** (pure-Go via `modernc.org/sqlite`, sin CGO, `WAL`, `PRAGMA foreign_keys = ON`, `MaxOpenConns(1)`) embebidos dentro de **Wails v2** en un puerto efímero local (`127.0.0.1:0`).
- **Migraciones seguras e idempotentes:** controladas con `PRAGMA user_version` + respaldo automático pre-migración (`VACUUM INTO`) en `DataDir/backups/`, además de logs estructurados rotados (`DataDir/logs/app.log`) y respaldo/restauración `.zip` con protección contra *Zip Slip*.
- **Motor de escalado, moldes y costos en COP:** resolución recursiva de sub-recetas con detección de ciclos, conversión automática de unidades (`mg`/`g`/`kg`, `ml`/`l`, `ud`), cálculo de volumen de moldes redondos/multipiso y desglose exacto al peso colombiano.
- **Calidad y TDD estricto:** guía de ingeniería en `AGENTS.md`, contrato OpenAPI 3.1 (`docs/openapi.yaml`) validado en pruebas automáticas, `go test -race ./...`, Vitest + Testing Library, Biome, `tsc --noEmit`, guardrail automático del Design System (`./scripts/check-design-system.sh`), auditoría de vulnerabilidades (`govulncheck` + `npm audit --audit-level=high`) y CI/CD en GitHub Actions (`pull_request` hacia `main`/`dev`, `push` en `main`, escaneo semanal de CVEs y releases por tags `v*`).
- **Actualizador offline-safe:** consulta silenciosa a GitHub Releases (timeout corto, nunca interrumpe sin internet), verificación de integridad **SHA-256** contra `checksums.txt` y lanzamiento directo del instalador manteniendo intactos los datos en `%AppData%\DolceDelizia`.

---

## Arquitectura

```mermaid
flowchart LR
    UI["Frontend (React 19 + TypeScript + Tailwind v4)"]
    Wails["Wails v2 Desktop Shell (macOS / Windows)"]
    API["Embedded Go + Gin REST API (/api/v1)"]
    Cron["Daily Trends Scheduler (Goroutines)"]
    Updater["In-App Updater (SHA-256)"]
    DB[("SQLite WAL - dolcedelizia.db")]
    Media[("Local Media - images/")]
    GH["GitHub Releases (Opcional / Online)"]
    Pinterest["Pinterest Public RSS"]

    UI <--> Wails
    UI <--> API
    API <--> DB
    API <--> Media
    API <--> Updater
    Updater -.-> GH
    Cron <--> DB
    Cron --> Media
    Cron -.-> Pinterest
```

---

## Módulos principales

| Módulo | Capacidades |
| :--- | :--- |
| **Inicio (Dashboard)** | Métricas en vivo, próximos pedidos, widget de cumpleaños y fechas especiales (30 días) con copia a WhatsApp, recetas recientes, tandas activas y despensa. |
| **Mis Recetas** | CRUD con foto recortable (`16:10`), favoritos, sub-recetas anidadas, dimensiones de molde, conversor de moldes redondos/multipiso, escalador recursivo, estimado de stock y **Modo Paso a Paso**. |
| **Ingredientes** | Catálogo maestro (`g`, `ml`, `ud`), precios de compra o estimados en COP, merma, proveedor e historial de variación de precios. |
| **Costos y Arma tu Torta** | Configuración de tarifas en COP, resumen de rentabilidad, cotizador en vivo con margen real y simulación de precio fijado, **Arma tu Torta** modular (capas + mise en place + guardar como receta / crear pedido / WhatsApp). |
| **Pedidos y Agenda** | Encargos multi-ítem (recetas + libres), vista Lista y Agenda de entregas, abonos parciales por método de pago, foto de referencia, inicio de producción en 1 clic y alerta automática de alergias del cliente. |
| **Clientes (Mini-CRM)** | Directorio con alergias/restricciones, gustos favoritos, múltiples fechas especiales (cumpleaños, hijos, aniversarios), historial de pedidos y recordatorios con mensaje listo para WhatsApp. |
| **Compras Inteligentes** | Lista consolidada a partir de pedidos pendientes, recetas puntuales y stock bajo de despensa, redondeo a paquetes de compra, presupuesto en COP y carga automática a despensa + actualización de precios. |
| **Finanzas** | Resumen mensual en COP (caja cobrada por método, ventas, costos, gastos fijos/variables, punto de equilibrio, fondo de crecimiento y tendencia de 6 meses). |
| **Mi Despensa** | Control de stock por categoría, alertas de stock bajo/agotado, ajuste rápido `+/-` y vínculo con ingredientes. |
| **Producción** | Tandas con *snapshot* inmutable de ingredientes y costos teóricos vs. reales, varianza (`%`) y descuento transaccional de stock. |
| **Próximas Creaciones** | Tablero Kanban de 4 estados (`Ideas` → `Planificadas` → `En proceso` → `Completadas`) y vista Agenda. |
| **Tendencias, Notas y Fotos** | Feed diario de Pinterest cacheado offline, apuntes rápidos con etiquetas y galería local con recorte y lightbox. |
| **Configuración** | Tema claro / oscuro ciruela, respaldo y restauración `.zip` en 1 clic, carpeta de datos local y **Actualizaciones de la aplicación**. |

---

## Stack tecnológico

- **Backend:** Go 1.26, Gin, SQLite (`modernc.org/sqlite`), `log/slog`, `net/http`
- **Desktop:** Wails v2 (Windows NSIS `.exe` y macOS Universal `.app`)
- **Frontend:** React 19, TypeScript, Vite 7, Tailwind CSS v4, React Router v7, Lucide Icons, Fontsource (fuentes offline)
- **Calidad y CI/CD:** Vitest, Testing Library, Biome, `golangci-lint`, OpenAPI 3.1, GitHub Actions (`ci.yml` y `release.yml`)

---

## Estructura del proyecto

```text
.
├── AGENTS.md                # Guía de ingeniería, TDD estricto, Design System y política de releases
├── docs/openapi.yaml        # Contrato OpenAPI 3.1 de la API local
├── scripts/                 # Guardrails automáticos (Design System)
├── .github/workflows/       # CI (pruebas + lint) y Release (compilación .exe / .app + SHA-256)
├── cmd/api/                 # Binario standalone de la API local
├── pkg/localapp/            # Servidor local embebido, wiring y pruebas E2E HTTP / contrato
├── internal/
│   ├── database/            # SQLite (WAL, FK), migraciones versionadas y respaldo VACUUM INTO
│   ├── logging/             # Logs estructurados rotados en DataDir/logs/app.log
│   ├── backup/              # Exportación/restauración .zip transaccional
│   ├── updater/             # Verificador de GitHub Releases + descarga verificada SHA-256
│   ├── http/                # Router Gin, CORS, /health y /media
│   ├── units/               # Conversión de unidades y normalización de texto
│   ├── ingredient/          # Catálogo e historial de precios en COP
│   ├── recipe/              # Recetas, sub-recetas, escalado recursivo e imágenes
│   ├── costing/             # Motor de costos en COP, margen real y Arma tu Torta modular
│   ├── execution/           # Tandas de producción, snapshots de costo y descuento de stock
│   ├── order/               # Pedidos multi-ítem, agenda de entregas y abonos
│   ├── shopping/            # Lista de compras consolidada por paquetes
│   ├── finance/             # Gastos, resumen mensual, punto de equilibrio y tendencia
│   ├── client/              # Mini-CRM de clientes, alergias y recordatorios de fechas
│   ├── pantry/              # Control de stock en despensa
│   ├── note/                # Notas rápidas
│   ├── upcoming/            # Próximas creaciones (Kanban / Agenda)
│   ├── photo/               # Galería local de fotos
│   └── trends/              # Scheduler diario y parser RSS de Pinterest
└── desktop/                 # App Wails v2 + frontend React/TypeScript
    ├── app.go               # Ciclo de vida nativo, bindings JS/Go y cierre limpio para updates
    └── frontend/src/        # Atomic Design + features por dominio
```

---

## Inicio rápido

### Requisitos
- **Go 1.26+**
- **Node.js 20+** y **npm**
- **Wails CLI v2** (solo para ejecutar o compilar la app de escritorio)

### Comandos principales (`Makefile`)

```bash
# Ejecutar toda la suite de calidad (Go -race, vet, Vitest, Biome, tsc, build y Design System)
make check

# Ejecutar la app de escritorio en desarrollo (backend + SQLite + frontend con hot-reload)
make desktop

# Ejecutar API local (127.0.0.1:8080) + frontend Vite (localhost:5173) en navegador
make dev

# Ejecutar pruebas del backend con detector de carreras
make test

# Compilar instaladores nativos localmente (opcional; en producción usar tags + GitHub Actions)
make desktop-build-mac
make desktop-installer-windows
```

---

## Publicar una nueva versión (Releases y Actualizaciones)

Las compilaciones oficiales para Windows (`.exe` NSIS) y macOS (`.zip` Universal) se generan automáticamente en **GitHub Actions** (`.github/workflows/release.yml`):

1. Actualiza la versión en `desktop/wails.json` (`productVersion`) y `internal/updater/version.go` (`CurrentVersion`).
2. Verifica que `make check` pase al 100% y que este `README.md` refleje los cambios.
3. Publica un tag semántico:
   ```bash
   git tag v2.1.0
   git push origin v2.1.0
   ```
4. GitHub Actions valida las pruebas, compila ambos paquetes, genera `checksums.txt` (SHA-256) y publica el **GitHub Release**. La app instalada en el equipo de la usuaria detectará la actualización automáticamente en **Configuración** (y mediante un aviso discreto al abrir) sin perder ningún dato local.
