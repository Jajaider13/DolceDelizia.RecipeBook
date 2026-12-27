package logging_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"DolceDelizia.RecipeBook/internal/logging"
)

func TestRotatingWriterRotatesAndCapsBackups(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")

	w, err := logging.NewRotatingWriter(logPath, 100, 2)
	if err != nil {
		t.Fatalf("NewRotatingWriter: %v", err)
	}
	defer w.Close()

	// Escribir 5 bloques de 60 bytes para forzar múltiples rotaciones.
	for i := 0; i < 5; i++ {
		line := strings.Repeat("x", 59) + "\n"
		if _, err := w.Write([]byte(line)); err != nil {
			t.Fatalf("Write %d: %v", i, err)
		}
	}

	if _, err := os.Stat(logPath); err != nil {
		t.Fatalf("expected active log file: %v", err)
	}
	if _, err := os.Stat(logPath + ".1"); err != nil {
		t.Fatalf("expected backup .1: %v", err)
	}
	if _, err := os.Stat(logPath + ".2"); err != nil {
		t.Fatalf("expected backup .2: %v", err)
	}
	if _, err := os.Stat(logPath + ".3"); !os.IsNotExist(err) {
		t.Fatalf("expected backup .3 to NOT exist (capped at 2), err=%v", err)
	}
}

func TestRotatingWriterConcurrent(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "concurrent.log")

	w, err := logging.NewRotatingWriter(logPath, 256, 2)
	if err != nil {
		t.Fatalf("NewRotatingWriter: %v", err)
	}
	defer w.Close()

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				_, _ = w.Write([]byte("concurrent log line entry\n"))
			}
		}()
	}
	wg.Wait()
}

func TestSetupWritesToLogFile(t *testing.T) {
	prev := slog.Default()
	defer slog.SetDefault(prev)

	dir := t.TempDir()
	closer, logPath, err := logging.Setup(dir, false)
	if err != nil {
		t.Fatalf("logging.Setup: %v", err)
	}

	slog.Info("evento de prueba dolce delizia", "modulo", "costing")

	if err := closer.Close(); err != nil {
		t.Fatalf("closer.Close: %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("ReadFile %s: %v", logPath, err)
	}
	if !strings.Contains(string(data), "evento de prueba dolce delizia") {
		t.Fatalf("expected log message in %s, got %q", logPath, string(data))
	}
}
