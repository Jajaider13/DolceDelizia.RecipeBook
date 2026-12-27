# AGENTS.md — DolceDelizia.RecipeBook

Guía de ingeniería, arquitectura, TDD estricto y convenciones para cualquier agente o desarrollador que trabaje en este repositorio.

---

## 1. Propósito y Arquitectura del Proyecto

**Dolce Delizia** es una aplicación de escritorio **100% offline-first** para un emprendimiento real de pastelería y repostería artesanal.

- **Stack:**
  - **Backend:** Go 1.26, Gin, SQLite embebido pure-Go (`modernc.org/sqlite`, `WAL`, `PRAGMA foreign_keys = ON`, `MaxOpenConns(1)`), `log/slog`.
  - **Desktop:** Wails v2 (binario autocontenido para macOS y Windows).
  - **Frontend:** React 19, TypeScript, Vite 7, Tailwind CSS v4, React Router v7, Lucide Icons, Fontsource (fuentes offline).

- **Mapa del repositorio:**
  - `cmd/api/` — punto de entrada CLI para correr la API local.
  - `pkg/localapp/` — ciclo de vida del servidor local embebido, wiring de módulos y pruebas E2E HTTP (`*_test.go`).
  - `internal/database/` — conexión SQLite, migraciones versionadas (`PRAGMA user_version`) y respaldo automático pre-migración (`VACUUM INTO`).
  - `internal/logging/` — logger estructurado `slog` persistido y rotado en `DataDir/logs/app.log`.
  - `internal/backup/` — exportación y restauración transaccional `.zip` (BD + `images/`) con protección contra Zip Slip.
  - `internal/updater/` — verificación silenciosa (100% tolerante a offline) y descarga verificada con SHA-256 desde GitHub Releases.
  - `.github/workflows/release.yml` — compilación automática de instaladores Windows NSIS (`.exe`) y macOS Universal (`.zip`) + `checksums.txt` al etiquetar `v*`.
  - `docs/openapi.yaml` — contrato OpenAPI 3.1 de la API local validado en `pkg/localapp/contract_test.go`.
  - `internal/http/` — router Gin, CORS, `/health`, `/media/:filename`.
  - `internal/units/` — conversión de unidades (`mg`/`g`/`kg`, `ml`/`l`, `ud`) y normalización de texto.
  - `internal/<dominio>/` — módulos por vertical slice (`ingredient`, `recipe`, `costing`, `execution`, `pantry`, `order`, `shopping`, `finance`, `client`, `note`, `upcoming`, `photo`, `trends`).
  - `desktop/frontend/src/` — `components/` (Atomic Design), `features/<dominio>/`, `lib/`, `styles/`.

- **Estructura obligatoria para cada módulo Go en `internal/<dominio>/`:**
  - `model.go` (entidades y DTOs de dominio)
  - `errors.go` (errores centinela de dominio)
  - `repository.go` (acceso a SQLite y transacciones)
  - `service.go` (reglas de negocio y validaciones)
  - `http.go` (handlers Gin y mapeo de errores a HTTP)
  - `*_test.go` (pruebas unitarias y de integración)

---

## 2. Protocolo de TDD Estricto (OBLIGATORIO)

Todo desarrollo de una nueva funcionalidad, cambio de regla de negocio o corrección de bug **debe seguir estrictamente el ciclo Red → Green → Refactor**:

1. **Red (Prueba primero):**
   - Antes de tocar código de producción, escribir la prueba que especifica el comportamiento esperado (o que reproduce exactamente el bug).
   - Ejecutar la prueba y **verificar que falla por la razón esperada** (no por error de compilación accidental sin sentido, sino porque la funcionalidad aún no existe o el bug está presente).
2. **Green (Implementación mínima):**
   - Escribir el mínimo código de producción limpio necesario para hacer pasar la prueba nueva sin romper las existentes.
3. **Refactor (Limpieza segura):**
   - Eliminar duplicación, mejorar nombres y simplificar la estructura **manteniendo toda la suite en verde**.

### Estándares de pruebas

- **Backend (Go):**
  - Usar **SQLite real en directorio temporal** (`t.TempDir()` + `database.OpenSQLite`) en pruebas de repositorio, servicio e integración; evitar mocks frágiles de SQL.
  - Usar **table-driven tests** para lógica pura y cálculos (`internal/units`, fórmulas de `internal/costing`, validadores, escalado recursivo en `internal/recipe`).
  - Cubrir siempre casos borde: valores en `0`, negativos, división por cero, ciclos en sub-recetas, unidades incompatibles, límites de porcentajes (ej. margen real `< 95%`), doble cierre de ejecuciones y registros inexistentes.
  - Agregar o ampliar pruebas E2E HTTP en `pkg/localapp/*_test.go` cuando un cambio cruce varios módulos o altere contratos REST.
  - Ejecutar siempre:
    ```bash
    go test -race ./...
    go vet ./...
    ```
- **Frontend (React / TypeScript):**
  - Mantener la lógica de negocio y formateo en funciones puras dentro de `src/lib/` o helpers puros por feature y escribir pruebas unitarias/componentes con **Vitest + Testing Library** siguiendo Red → Green → Refactor.
  - Validar siempre tests, linter, compilación estricta y bundle:
    ```bash
    cd desktop/frontend && npm test && npm run lint && npx tsc --noEmit && npm run build
    ```
- **Reglas no negociables:**
  - **Prohibido** marcar una tarea como terminada sin tests que cubran el cambio.
  - **Prohibido** usar `t.Skip`, comentar aserciones o debilitar expectativas para forzar un "verde".
  - En correcciones de bugs, la prueba de regresión es obligatoria y debe fallar antes del fix.

---

## 3. Base de Datos y Persistencia Offline (SQLite)

Esta app almacena datos reales de negocio en el computador de la usuaria. **La integridad de datos es prioridad máxima.**

- Toda migración de esquema en `internal/database/sqlite.go` debe ser **aditiva, idempotente y retrocompatible** con bases de datos creadas en versiones anteriores. Nunca borrar ni truncar tablas de usuario.
- Toda operación multi-tabla (receta + ingredientes/sub-recetas/pasos/extras, historial de precios, descuento de stock en `ejecuciones`) debe ejecutarse dentro de **una única transacción** (`BeginTx` + `defer tx.Rollback()`).
- En endpoints `PATCH`, cuando un campo nullable deba poder limpiarse explícitamente a `NULL` (ej. `precio_venta_fijado` o overrides de margen), **no depender únicamente de `COALESCE`**: usar tipos explícitos (`NullableFloat` con `Set`/`Value`, o flags `Clear*`).
- Mantener `PRAGMA foreign_keys = ON`, `PRAGMA journal_mode = WAL` y `SetMaxOpenConns(1)`.

---

## 4. Reglas de Dominio y Precisión

- **Cero suposiciones silenciosas:** si una regla de negocio, fórmula o comportamiento UX no está explícito, preguntar al usuario antes de asumir o inventar defaults.
- **Dinero en COP:**
  - Trabajar en Pesos Colombianos (`COP`), sin decimales en la presentación (`$ 85.000`).
  - Usar **margen real sobre precio de venta** (`Precio = COT / (1 - sumaPctVenta)`), validando `sumaPctVenta < 0.95`.
  - Redondeo comercial hacia arriba configurable (`0`, `100`, `500`, `1000` COP) asegurando que la suma del desglose cuadre al peso exacto con el precio cobrado.
- **Configuración inicial:** los parámetros globales de costos inician en `0` (`configurado: false`) para no asumir tarifas irreales.

---

## 5. Frontend y Sistema de Diseño

Consultar siempre `desktop/frontend/docs/DESIGN_SYSTEM.md` y `desktop/frontend/src/styles/tokens.css` antes de crear o editar vistas.

- **Prohibido en cualquier vista o componente:**
  - Clases Tailwind crudas `bg-white`, `neutral-*`, `red-*`, `emerald-*`, `amber-*`, `rounded-md`, `rounded-lg`.
  - Diálogos nativos `window.confirm()`, `window.alert()`, `window.prompt()`.
  - Decoración floral dentro de tablas o formularios.
- **Obligatorio:**
  - Usar tokens semánticos: `bg-surface`, `bg-surface-elevated`, `bg-surface-subtle`, `brand-*`, `mint-*`, `accent-*`, `sky-*`, `berry-*`, `success`, `warning`, `danger`, `info`, `rounded-card`, `rounded-control`, `rounded-badge`, `rounded-pill`.
  - Reutilizar los componentes de `desktop/frontend/src/components/`.
  - Verificar compatibilidad visual tanto en **modo claro** como en **modo oscuro ciruela**.
  - Incluir `aria-label` en todo `IconButton` y usar `ConfirmDialog` para confirmaciones destructivas.

---

## 6. Errores, Seguridad y Comandos Clave

- Envolver errores con contexto usando `%w` (`fmt.Errorf("contexto: %w", err)`).
- Mapear errores centinela de dominio a códigos HTTP en `http.go`; nunca filtrar mensajes internos de SQL al frontend.
- Validar nombres de archivo y rutas de media contra *path traversal* (`filepath.Base`, rechazar `..`, `/` y `\`).
- **Comandos principales (`Makefile`):**
  - `make check` — corre toda la suite de calidad (Go tests `-race`, `go vet`, `golangci-lint` si está instalado, Vitest, Biome lint, `tsc --noEmit`, `vite build` y `./scripts/check-design-system.sh`).
  - `make dev` — levanta API local (`127.0.0.1:8080`) + Vite (`localhost:5173`).
  - `make test` — ejecuta `go test -v -race ./...`.
  - `make desktop` — levanta la app Wails en modo desarrollo.
  - `make desktop-build-mac` / `make desktop-installer-windows` — empaquetado nativo.

---

## 7. Documentación, Versionado y Releases (`.exe` / `.app`)

- **Actualización obligatoria de `README.md`:** cada cambio funcional, módulo nuevo, cambio de arquitectura o nuevo comando DEBE reflejarse en `README.md` (y en `docs/openapi.yaml` si afecta endpoints) antes de dar por terminada la tarea.
- **No compilar `.exe` al final de cada sesión:** durante sesiones normales de desarrollo **no** generar binarios `.exe` ni commitear ejecutables al repositorio; basta con pasar `make check`.
- **Flujo oficial de Releases (entrega de actualizaciones a la usuaria):**
  1. Actualizar la versión semántica en `desktop/wails.json` (`productVersion`) y en `internal/updater/version.go` (`CurrentVersion`).
  2. Asegurar que `make check` pase al 100% y que `README.md` esté al día.
  3. Crear y publicar el tag semántico:
     ```bash
     git tag v2.1.0
     git push origin v2.1.0
     ```
  4. `.github/workflows/release.yml` ejecuta el quality gate, compila automáticamente el instalador Windows NSIS (`DolceDelizia-vX.Y.Z-windows-amd64-installer.exe`) y el paquete macOS Universal (`.zip`), genera `checksums.txt` (SHA-256) y publica el GitHub Release.
  5. La app instalada en el equipo de la usuaria detecta el nuevo release automáticamente (cuando hay internet, sin afectar el modo offline), verifica el SHA-256 y ejecuta el instalador conservando intactos los datos en `%AppData%\DolceDelizia` (con migración automática + respaldo previo `VACUUM INTO`).

---

## 8. Definition of Done (Checklist obligatoria)

Ninguna tarea se considera completa hasta verificar todos los puntos:

- [ ] Pruebas escritas primero siguiendo **TDD estricto (Red → Green → Refactor)**.
- [ ] `make check` pasa al 100% (Go `-race`, `go vet`, Vitest, Biome, `tsc`, Vite build y Design System guardrail).
- [ ] Contratos en `docs/openapi.yaml` y tipos TS sincronizados con los handlers Go.
- [ ] `README.md` actualizado con los cambios, nuevos módulos o comandos introducidos.
- [ ] Sin cambios fuera del alcance solicitado.
