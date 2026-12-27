package main

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	goruntime "runtime"
	"time"

	"DolceDelizia.RecipeBook/pkg/localapp"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type AppInfo struct {
	ApiBaseURL string `json:"api_base_url"`
	DataDir    string `json:"data_dir"`
	DBPath     string `json:"db_path"`
	ImagesDir  string `json:"images_dir"`
	LogsPath   string `json:"logs_path"`
}

// App struct
type App struct {
	ctx      context.Context
	server   *localapp.Server
	startErr string
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup inicia la BD SQLite y el servidor HTTP embebido dentro del proceso.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	srv, err := localapp.Start(ctx, localapp.Options{
		Addr:        "127.0.0.1:0",
		ReleaseMode: true,
		OnQuit: func() {
			if a.ctx != nil {
				wruntime.Quit(a.ctx)
			}
		},
	})
	if err != nil {
		a.startErr = err.Error()
		slog.Error("no se pudo iniciar el servidor embebido", "error", err)
		return
	}
	a.server = srv
	slog.Info("servidor embebido listo", "url", srv.BaseURL(), "data_dir", srv.DataDir())
}

// shutdown cierra limpiamente el servidor HTTP y SQLite al salir de la app.
func (a *App) shutdown(ctx context.Context) {
	if a.server == nil {
		return
	}
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := a.server.Shutdown(shutdownCtx); err != nil {
		slog.Error("error cerrando servidor embebido", "error", err)
	}
}

// GetApiBaseURL devuelve la URL local (puerto efímero) del servidor embebido.
func (a *App) GetApiBaseURL() string {
	if a.server == nil {
		return ""
	}
	return a.server.BaseURL()
}

// GetAppInfo devuelve las rutas locales donde se almacenan la BD y las fotos.
func (a *App) GetAppInfo() AppInfo {
	if a.server == nil {
		return AppInfo{}
	}
	return AppInfo{
		ApiBaseURL: a.server.BaseURL(),
		DataDir:    a.server.DataDir(),
		DBPath:     a.server.DBPath(),
		ImagesDir:  a.server.ImagesDir(),
		LogsPath:   a.server.LogsPath(),
	}
}

// OpenDataFolder abre la carpeta de datos local en el explorador del sistema.
func (a *App) OpenDataFolder() error {
	if a.server == nil {
		return fmt.Errorf("servidor local no inicializado")
	}
	dir := a.server.DataDir()
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	return cmd.Start()
}

// toggleFullscreen alterna pantalla completa (no exportado: no genera bindings).
func (a *App) toggleFullscreen() {
	if a.ctx == nil {
		return
	}
	if wruntime.WindowIsFullscreen(a.ctx) {
		wruntime.WindowUnfullscreen(a.ctx)
	} else {
		wruntime.WindowFullscreen(a.ctx)
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
