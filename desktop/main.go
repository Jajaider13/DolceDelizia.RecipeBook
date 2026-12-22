package main

import (
	"embed"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:            "Dolce Delizia",
		Width:            1280,
		Height:           800,
		MinWidth:         360,
		MinHeight:        600,
		WindowStartState: options.Maximised,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 250, G: 246, B: 253, A: 255},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Menu:             buildMenu(app),
		Bind: []interface{}{
			app,
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarDefault(),
			About: &mac.AboutInfo{
				Title:   "Dolce Delizia",
				Message: "Recetario y producción de repostería",
			},
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			Theme:                windows.SystemDefault,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

// buildMenu crea el menú nativo. En Windows no se muestra barra de menú
// (F11 se maneja desde el frontend); en macOS es necesario para que
// funcionen los atajos de edición (⌘C/⌘V/⌘X/⌘A) y ⌃⌘F.
func buildMenu(app *App) *menu.Menu {
	if goruntime.GOOS != "darwin" {
		return nil
	}

	m := menu.NewMenu()
	m.Append(menu.AppMenu())
	m.Append(menu.EditMenu())

	view := m.AddSubmenu("Ver")
	view.AddText(
		"Pantalla completa",
		keys.Combo("f", keys.CmdOrCtrlKey, keys.ControlKey),
		func(_ *menu.CallbackData) { app.toggleFullscreen() },
	)

	m.Append(menu.WindowMenu())
	return m
}
