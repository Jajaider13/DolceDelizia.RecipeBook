# Dolce Delizia — App de Escritorio 100% Local (Wails)

Aplicación de escritorio multiplataforma (Windows y macOS) **completamente autocontenida y sin conexión**: incluye el frontend, el servidor backend y la base de datos SQLite en un solo ejecutable (`.exe` / `.app`), sin depender de internet, dominios, Docker ni servidores externos.

## Almacenamiento local

La aplicación crea y gestiona automáticamente sus datos en la carpeta del usuario del sistema:

- **Windows:** `%AppData%\DolceDelizia\`
- **macOS:** `~/Library/Application Support/DolceDelizia/`

Dentro encontrarás:
- `dolcedelizia.db` — base de datos SQLite local (ingredientes, recetas y producción).
- `images/` — fotos locales de las recetas (JPG, PNG, WebP).

Desde **Configuración → Abrir carpeta de datos** puedes abrir esta carpeta directamente para hacer copias de seguridad o trasladar tus datos a otro PC.

## Requisitos en el PC destino

- **Windows 10/11:** ninguno (solo el runtime **Microsoft Edge WebView2**, que ya viene preinstalado en Windows 10/11). Basta con copiar y abrir `DolceDelizia.exe`.
- **macOS:** ninguno; abre `DolceDelizia.app`.

## Desarrollo

```bash
cd desktop
wails dev
```

## Compilación (Windows y macOS)

Desde la raíz del repositorio:

- **Windows — Instalador recomendado (`DolceDelizia-amd64-installer.exe`):** `make desktop-installer-windows`
  - Instala automáticamente **WebView2 Runtime** si al PC le falta, copia `DolceDelizia.exe`, crea accesos directos en el **Escritorio** y **Menú Inicio** con el icono de la hortensia y registra el desinstalador (sin borrar tus recetas ni fotos).
  - En macOS requiere `brew install makensis`.
- **Windows — Ejecutable directo (`DolceDelizia.exe`):** `make desktop-build-windows`
- **macOS (Universal: Intel + Apple Silicon):** `make desktop-build-mac`
- **Ambos:** `make desktop-build-all`

## Pantalla completa y atajos

La aplicación inicia **maximizada** y permite alternar pantalla completa desde el pie del menú lateral, desde **Configuración** o por teclado:

- **Windows:** `F11`
- **macOS:** `⌃⌘F` (menú nativo *Ver → Pantalla completa*; incluye menú *Edición* para `⌘C` / `⌘V` / `⌘X` / `⌘A`).
