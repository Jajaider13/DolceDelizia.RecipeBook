# Dolce Delizia — Recetario y Gestión de Producción de Repostería

Aplicación de escritorio **multiplataforma y 100% offline-first** (Windows y macOS) diseñada para un **emprendimiento real de repostería artesanal**. Centraliza el recetario, automatiza el escalado de tandas con sub-recetas, controla el inventario de despensa en tiempo real y estandariza la producción diaria — todo empaquetado en un **solo ejecutable autocontenido** sin costos de servidor, sin depender de internet y sin fricción operativa en cocina.

---

## Contexto e impacto en el emprendimiento

Antes de esta herramienta, la operación diaria dependía de recetas dispersas en notas, cálculos manuales de proporciones al cambiar el tamaño de un pedido y revisión visual de la despensa — lo que generaba tiempos muertos antes de hornear, errores de cálculo en sub-recetas y faltantes imprevistos de insumos.

Con **Dolce Delizia** en uso diario se logró:
- **Centralización total del conocimiento del negocio:** recetas, sub-recetas reutilizables (masas, rellenos, coberturas), pasos, fotos de referencia y apuntes de cocina en un único repositorio local con respaldo sencillo.
- **Reducción drástica de tiempos de preparación y escalado:** pasar de recalcular manualmente cada ingrediente y sub-receta a obtener el *mise en place* consolidado en segundos, además de un **Modo Paso a Paso** navegable con teclado para seguir la receta sin interrumpir el trabajo en cocina.
- **Solución al descontrol de despensa:** validación automática de disponibilidad de stock antes de producir (generando la lista exacta de compras con faltantes) y **descuento automático transaccional** al completar cada tanda.
- **Estandarización y trazabilidad de producción:** cada lote guarda un *snapshot* inmutable de las cantidades usadas y registra la varianza real vs. esperada para calibrar mermas y mantener consistencia entre pedidos.
- **Cero costos de infraestructura:** diseñada deliberadamente como un proyecto ágil y autocontenido (SQLite + Go embebidos en Wails) que corre localmente en el PC del emprendimiento sin suscripciones cloud ni mantenimiento de servidores.

---

## Aspectos técnicos destacados

- **Arquitectura autocontenida (Single-Binary):** servidor HTTP **Go + Gin** y base de datos **SQLite** (pure-Go via `modernc.org/sqlite`, sin CGO, modo `WAL` y llaves foráneas activas) embebidos dentro de **Wails v2**, expuestos en un puerto efímero local (`127.0.0.1:0`) con apagado limpio y `WAL checkpoint`.
- **Motor de escalado recursivo con sub-recetas:** explota árboles de sub-recetas multinivel con detección de ciclos, conversión automática de unidades (`mg`/`g`/`kg`, `ml`/`l`, `ud`) y consolidación total de *mise en place*.
- **Estimado y descuento transaccional de stock:** al escalar una receta calcula en vivo si alcanza el stock de **Mi Despensa** (generando lista de compras con faltantes exactos); al completar una tanda de producción descuenta los insumos (directos y de sub-recetas) dentro de una **única transacción SQLite** protegida contra doble cierre.
- **Sincronización diaria en segundo plano (`Tendencias`):** scheduler concurrente en Go (con semáforo de concurrencia y persistencia de estado en SQLite) que sincroniza perfiles y tableros públicos de **Pinterest**, clasifica ideas por categoría y descarga imágenes localmente para consulta offline.
- **Sistema de diseño propio y UX de cocina:** **React 19 + TypeScript + Tailwind CSS v4** bajo *Atomic Design* con tema claro/oscuro semántico, editor/recortador de imágenes en `<canvas>` sin dependencias externas y **Modo Paso a Paso** navegable con teclado (`Espacio`, `←`, `→`, `R`).
- **Pruebas end-to-end con detector de carreras (`-race`):** cobertura de ciclo completo de API, imágenes en disco, sub-recetas multinivel, conversión de unidades, descuento transaccional y scheduler de tendencias.

---

## Arquitectura

```mermaid
flowchart LR
    UI["Frontend (React 19 + TypeScript + Tailwind v4)"]
    Wails["Wails v2 Desktop Shell (macOS / Windows)"]
    API["Embedded Go + Gin REST API (/api/v1)"]
    Cron["Daily Trends Scheduler (Goroutines)"]
    DB[("SQLite (WAL) - dolcedelizia.db")]
    Media[("Local Media Storage - images/")]
    Pinterest["Pinterest Public RSS"]

    UI <--> Wails
    UI <--> API
    API <--> DB
    API <--> Media
    Cron <--> DB
    Cron --> Media
    Cron --> Pinterest
```

---

## Módulos principales

| Módulo | Capacidades |
| :--- | :--- |
| **Dashboard** | Métricas en vivo (recetas, despensa, fotos, próximas creaciones), recetas recientes con favoritos, tandas activas y widgets rápidos. |
| **Mis Recetas** | CRUD completo con foto recortable (`16:10`), favoritos, sub-recetas anidadas, escalador por rendimiento o factor, estimado de stock y **Modo Paso a Paso** con checklist marcable. |
| **Ingredientes** | Catálogo maestro con unidades base (`g`, `ml`, `ud`) y protección de integridad referencial. |
| **Mi Despensa** | Control de stock por categoría, alertas de stock bajo/agotado, ajuste rápido `+/-` y vínculo opcional con ingredientes del catálogo. |
| **Producción** | Inicio de tandas con **snapshot inmutable** del escalado, registro de rendimiento real, cálculo de varianza (`%`) y descuento automático de stock al completar. |
| **Próximas Creaciones** | Tablero Kanban de 4 estados (`Ideas` → `Planificadas` → `En proceso` → `Completadas`) y vista Agenda por fecha objetivo. |
| **Tendencias** | Feed diario de tableros de Pinterest clasificados por categoría, imágenes cacheadas en local, enlaces oficiales y envío en 1 clic a *Próximas Creaciones*. |
| **Mis Notas** | Apuntes creativos con fijado prioritario, etiquetas dinámicas y vínculo a recetas. |
| **Mis Fotos** | Galería unificada (fotos propias + portadas de recetas), recorte interactivo multi-proporción y visor lightbox. |

---

## Stack tecnológico

- **Backend:** Go 1.26, Gin, SQLite (`modernc.org/sqlite`), `log/slog`, `net/http`
- **Desktop:** Wails v2 (macOS Universal `.app` y Windows NSIS `.exe`)
- **Frontend:** React 19, TypeScript, Vite 7, Tailwind CSS v4, React Router v7, Lucide Icons, Fontsource (fuentes empaquetadas offline)

---

## Estructura del proyecto

```text
.
├── cmd/api/                 # Binario standalone de la API local
├── pkg/localapp/            # Arranque/apagado del servidor embebido + tests integrales
├── internal/
│   ├── database/            # Conexión SQLite (WAL, FK) y migraciones aditivas
│   ├── http/                # Router Gin, CORS, /health y servidor de /media
│   ├── units/               # Conversión de unidades y normalización de texto
│   ├── ingredient/          # Catálogo de ingredientes
│   ├── recipe/              # Recetas, sub-recetas, escalado recursivo e imágenes
│   ├── execution/           # Tandas de producción y descuento transaccional de stock
│   ├── pantry/              # Control de stock en despensa
│   ├── note/                # Notas rápidas
│   ├── upcoming/            # Agenda / tablero de próximas creaciones
│   ├── photo/               # Galería local de fotos
│   └── trends/              # Scheduler diario, parser RSS de Pinterest y clasificador
└── desktop/                 # App Wails v2 + frontend React/TypeScript
    ├── app.go               # Ciclo de vida nativo y bindings JS/Go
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
# Ejecutar la app de escritorio en desarrollo (backend + SQLite + frontend con hot-reload)
make desktop

# Ejecutar API local (127.0.0.1:8080) + frontend Vite (localhost:5173) en navegador
make dev

# Ejecutar todas las pruebas del backend con race detector
make test

# Compilar instalador de Windows (NSIS .exe)
make desktop-installer-windows

# Compilar app nativa de macOS (Universal: Intel + Apple Silicon)
make desktop-build-mac
```

---

## Almacenamiento local

Los datos se guardan automáticamente en la carpeta de configuración del sistema operativo del usuario:
- **macOS:** `~/Library/Application Support/DolceDelizia/`
- **Windows:** `%AppData%\DolceDelizia\`

Incluye `dolcedelizia.db` (SQLite) e `images/` (fotos locales), accesibles directamente desde **Configuración → Abrir carpeta de datos**.
