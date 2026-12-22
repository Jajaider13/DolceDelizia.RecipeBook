package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"DolceDelizia.RecipeBook/pkg/localapp"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv, err := localapp.Start(ctx, localapp.Options{
		DataDir: os.Getenv("DATA_DIR"),
		Addr:    "127.0.0.1:" + port,
	})
	if err != nil {
		logger.Error("no se pudo iniciar el servidor local", "error", err)
		os.Exit(1)
	}

	logger.Info("servidor local iniciado",
		"url", srv.BaseURL(),
		"db", srv.DBPath(),
		"images", srv.ImagesDir(),
	)

	<-ctx.Done()
	logger.Info("apagando servidor de forma segura...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("error durante el apagado", "error", err)
	}
	logger.Info("servidor detenido limpiamente")
}
