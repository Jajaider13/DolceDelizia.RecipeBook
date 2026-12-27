package updater_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"DolceDelizia.RecipeBook/internal/updater"
)

func TestCompareVersionsTableDriven(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"2.0.0", "2.0.0", 0},
		{"v2.0.0", "2.0.0", 0},
		{"2.0.0", "v2.1.0", -1},
		{"2.1.0", "2.0.9", 1},
		{"2.10.0", "2.2.0", 1},
		{"2.0.0-beta.1", "2.0.0", -1},
		{"3.0.0", "2.9.9", 1},
	}

	for _, tc := range tests {
		got := updater.CompareVersions(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestParseChecksumsAndSelectAsset(t *testing.T) {
	raw := "abcdef1234567890  DolceDelizia-v2.1.0-windows-amd64-installer.exe\n" +
		"1122334455667788  DolceDelizia-v2.1.0-macos-universal.zip\n"

	parsed := updater.ParseChecksums(raw)
	if parsed["DolceDelizia-v2.1.0-windows-amd64-installer.exe"] != "abcdef1234567890" {
		t.Fatalf("unexpected checksum map: %+v", parsed)
	}

	assets := []updater.ReleaseAsset{
		{Name: "DolceDelizia.exe", DownloadURL: "https://example.com/raw.exe"},
		{Name: "DolceDelizia-v2.1.0-windows-amd64-installer.exe", DownloadURL: "https://example.com/inst.exe"},
		{Name: "DolceDelizia-v2.1.0-macos-universal.zip", DownloadURL: "https://example.com/mac.zip"},
	}

	win := updater.SelectAsset(assets, "windows", "amd64")
	if win == nil || win.Name != "DolceDelizia-v2.1.0-windows-amd64-installer.exe" {
		t.Fatalf("expected windows installer asset, got %+v", win)
	}

	mac := updater.SelectAsset(assets, "darwin", "arm64")
	if mac == nil || mac.Name != "DolceDelizia-v2.1.0-macos-universal.zip" {
		t.Fatalf("expected macos zip asset, got %+v", mac)
	}
}

func TestCheckAndApplyWithValidAndInvalidChecksum(t *testing.T) {
	payload := []byte("fake-nsis-installer-binary-content")
	sum := sha256.Sum256(payload)
	validHash := hex.EncodeToString(sum[:])

	var serveBadHash bool
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/owner/repo/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v2.2.0",
				"name":         "Dolce Delizia v2.2.0",
				"body":         "Nuevo módulo de Clientes y Arma tu Torta",
				"html_url":     srv.URL + "/releases/v2.2.0",
				"published_at": "2026-12-27T00:00:00Z",
				"assets": []map[string]any{
					{
						"name":                 "DolceDelizia-v2.2.0-windows-amd64-installer.exe",
						"browser_download_url": srv.URL + "/download/installer.exe",
						"size":                 len(payload),
					},
					{
						"name":                 "checksums.txt",
						"browser_download_url": srv.URL + "/download/checksums.txt",
						"size":                 120,
					},
				},
			})
		case "/download/installer.exe":
			_, _ = w.Write(payload)
		case "/download/checksums.txt":
			h := validHash
			if serveBadHash {
				h = "0000000000000000000000000000000000000000000000000000000000000000"
			}
			_, _ = w.Write([]byte(h + "  DolceDelizia-v2.2.0-windows-amd64-installer.exe\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	var launchedPath string
	dlDir := t.TempDir()
	svc := updater.NewService(updater.Config{
		Repo:               "owner/repo",
		CurrentVersion:     "2.0.0",
		APIBaseURL:         srv.URL,
		GOOS:               "windows",
		GOARCH:             "amd64",
		DownloadDir:        dlDir,
		AllowInsecureLocal: true,
		Launcher: func(path string) error {
			launchedPath = path
			return nil
		},
	})

	// 1. Check debe detectar nueva versión
	status := svc.Check(context.Background())
	if status.Offline || !status.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable=true and Offline=false, got %+v", status)
	}
	if status.LatestVersion != "2.2.0" || !status.HasChecksum {
		t.Fatalf("unexpected status: %+v", status)
	}

	// 2. Apply con checksum válido debe descargar, verificar y lanzar
	res, err := svc.Apply(context.Background())
	if err != nil {
		t.Fatalf("Apply valid: %v", err)
	}
	if !res.ChecksumVerified || !res.Launched || !res.ShouldQuit {
		t.Fatalf("unexpected apply result: %+v", res)
	}
	if launchedPath == "" || launchedPath != res.DownloadedPath {
		t.Fatalf("expected launcher called with %q, got %q", res.DownloadedPath, launchedPath)
	}

	// 3. Apply con checksum inválido debe fallar y eliminar el archivo
	serveBadHash = true
	launchedPath = ""
	if _, err := svc.Apply(context.Background()); !errors.Is(err, updater.ErrChecksumMismatch) {
		t.Fatalf("expected ErrChecksumMismatch, got %v", err)
	}
	if launchedPath != "" {
		t.Fatalf("launcher must not be called on checksum mismatch")
	}
	if _, statErr := os.Stat(res.DownloadedPath); !os.IsNotExist(statErr) {
		t.Fatalf("expected corrupted file to be removed, stat err=%v", statErr)
	}
}

func TestCheckOfflineDoesNotFail(t *testing.T) {
	svc := updater.NewService(updater.Config{
		Repo:           "owner/repo",
		CurrentVersion: "2.0.0",
		APIBaseURL:     "http://127.0.0.1:1", // puerto cerrado
		GOOS:           "windows",
		GOARCH:         "amd64",
	})

	status := svc.Check(context.Background())
	if !status.Offline || status.UpdateAvailable {
		t.Fatalf("expected Offline=true and UpdateAvailable=false, got %+v", status)
	}
}
