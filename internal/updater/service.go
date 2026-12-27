package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	maxAssetBytes    int64 = 250 << 20 // 250 MB
	maxChecksumBytes int64 = 1 << 20   // 1 MB
)

type Config struct {
	Repo               string
	CurrentVersion     string
	APIBaseURL         string
	GOOS               string
	GOARCH             string
	DownloadDir        string
	AllowInsecureLocal bool
	Launcher           func(path string) error
	OnQuit             func()
}

type Service struct {
	cfg            Config
	checkClient    *http.Client
	downloadClient *http.Client
}

func NewService(cfg Config) *Service {
	if strings.TrimSpace(cfg.Repo) == "" {
		if envRepo := strings.TrimSpace(os.Getenv("DOLCEDELIZIA_UPDATE_REPO")); envRepo != "" {
			cfg.Repo = envRepo
		} else {
			cfg.Repo = DefaultRepo
		}
	}
	if strings.TrimSpace(cfg.CurrentVersion) == "" {
		cfg.CurrentVersion = CurrentVersion
	}
	if strings.TrimSpace(cfg.APIBaseURL) == "" {
		cfg.APIBaseURL = "https://api.github.com"
	}
	cfg.APIBaseURL = strings.TrimRight(cfg.APIBaseURL, "/")
	if cfg.GOOS == "" {
		cfg.GOOS = runtime.GOOS
	}
	if cfg.GOARCH == "" {
		cfg.GOARCH = runtime.GOARCH
	}
	if cfg.DownloadDir == "" {
		cfg.DownloadDir = filepath.Join(os.TempDir(), "DolceDelizia-updates")
	}
	if cfg.Launcher == nil {
		cfg.Launcher = defaultLauncher(cfg.GOOS)
	}

	return &Service{
		cfg:            cfg,
		checkClient:    &http.Client{Timeout: 4 * time.Second},
		downloadClient: &http.Client{Timeout: 120 * time.Second},
	}
}

type githubRelease struct {
	TagName     string         `json:"tag_name"`
	Name        string         `json:"name"`
	Body        string         `json:"body"`
	HTMLURL     string         `json:"html_url"`
	PublishedAt string         `json:"published_at"`
	Assets      []ReleaseAsset `json:"assets"`
}

func (s *Service) fetchLatestRelease(ctx context.Context) (*githubRelease, int, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", s.cfg.APIBaseURL, s.cfg.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "DolceDelizia/"+s.cfg.CurrentVersion)

	resp, err := s.checkClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("status HTTP %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxChecksumBytes)).Decode(&rel); err != nil {
		return nil, resp.StatusCode, err
	}
	return &rel, resp.StatusCode, nil
}

func findChecksumAsset(assets []ReleaseAsset) *ReleaseAsset {
	for i := range assets {
		if strings.EqualFold(assets[i].Name, "checksums.txt") {
			return &assets[i]
		}
	}
	return nil
}

func (s *Service) Check(ctx context.Context) UpdateStatus {
	now := time.Now().UTC().Format(time.RFC3339)
	base := UpdateStatus{
		CurrentVersion: strings.TrimPrefix(s.cfg.CurrentVersion, "v"),
		CheckedAt:      now,
	}

	rel, statusCode, err := s.fetchLatestRelease(ctx)
	if err != nil {
		if statusCode == http.StatusNotFound {
			base.Offline = false
			base.Message = "Aún no hay versiones publicadas en GitHub Releases."
			return base
		}
		base.Offline = true
		base.Message = "Sin conexión para verificar actualizaciones (la app sigue funcionando 100% offline)."
		return base
	}

	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	base.LatestVersion = latest
	base.ReleaseName = rel.Name
	base.ReleaseNotes = rel.Body
	base.ReleaseURL = rel.HTMLURL
	base.PublishedAt = rel.PublishedAt
	base.HasChecksum = findChecksumAsset(rel.Assets) != nil

	if CompareVersions(s.cfg.CurrentVersion, rel.TagName) < 0 {
		base.UpdateAvailable = true
		if asset := SelectAsset(rel.Assets, s.cfg.GOOS, s.cfg.GOARCH); asset != nil {
			base.AssetName = asset.Name
			base.AssetURL = asset.DownloadURL
			base.AssetSize = asset.Size
		}
		base.Message = fmt.Sprintf("Hay una nueva versión disponible (v%s).", latest)
	} else {
		base.Message = "Tu aplicación está al día."
	}

	return base
}

func (s *Service) Apply(ctx context.Context) (*ApplyResult, error) {
	rel, _, err := s.fetchLatestRelease(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDownloadFailed, err)
	}
	if CompareVersions(s.cfg.CurrentVersion, rel.TagName) >= 0 {
		return nil, ErrNoUpdateAvailable
	}

	asset := SelectAsset(rel.Assets, s.cfg.GOOS, s.cfg.GOARCH)
	if asset == nil || asset.DownloadURL == "" {
		return nil, ErrUnsupportedAsset
	}

	safeName := filepath.Base(asset.Name)
	if safeName == "" || safeName == "." || safeName != asset.Name || strings.Contains(safeName, "..") || strings.ContainsAny(safeName, `/\`) {
		return nil, fmt.Errorf("%w: nombre de archivo inválido", ErrDownloadFailed)
	}

	if err := s.validateURL(asset.DownloadURL); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(s.cfg.DownloadDir, 0o755); err != nil {
		return nil, fmt.Errorf("creando carpeta temporal de actualización: %w", err)
	}

	destPath := filepath.Join(s.cfg.DownloadDir, safeName)
	actualHash, err := s.downloadAndHash(ctx, asset.DownloadURL, destPath)
	if err != nil {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("%w: %v", ErrDownloadFailed, err)
	}

	checksumVerified := false
	if csAsset := findChecksumAsset(rel.Assets); csAsset != nil && csAsset.DownloadURL != "" {
		if err := s.validateURL(csAsset.DownloadURL); err != nil {
			_ = os.Remove(destPath)
			return nil, err
		}
		csText, err := s.downloadText(ctx, csAsset.DownloadURL)
		if err != nil {
			_ = os.Remove(destPath)
			return nil, fmt.Errorf("%w: leyendo checksums.txt: %v", ErrDownloadFailed, err)
		}
		sums := ParseChecksums(csText)
		if expected, ok := sums[safeName]; ok {
			if !strings.EqualFold(expected, actualHash) {
				_ = os.Remove(destPath)
				return nil, ErrChecksumMismatch
			}
			checksumVerified = true
		}
	}

	if err := s.cfg.Launcher(destPath); err != nil {
		return nil, fmt.Errorf("iniciando instalador: %w", err)
	}

	shouldQuit := s.cfg.GOOS == "windows"
	msg := "Instalador descargado y abierto correctamente."
	if shouldQuit {
		msg = "Instalador iniciado. La aplicación se cerrará para completar la actualización (tus datos se conservan intactos)."
	}

	return &ApplyResult{
		DownloadedPath:   destPath,
		ChecksumVerified: checksumVerified,
		Launched:         true,
		ShouldQuit:       shouldQuit,
		Message:          msg,
	}, nil
}

func (s *Service) validateURL(rawURL string) error {
	if strings.HasPrefix(rawURL, "https://") {
		return nil
	}
	if s.cfg.AllowInsecureLocal && strings.HasPrefix(rawURL, "http://127.0.0.1") {
		return nil
	}
	return fmt.Errorf("%w: URL de descarga no segura", ErrDownloadFailed)
}

func (s *Service) downloadAndHash(ctx context.Context, url, destPath string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "DolceDelizia/"+s.cfg.CurrentVersion)

	resp, err := s.downloadClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	limited := io.LimitReader(resp.Body, maxAssetBytes+1)
	n, err := io.Copy(io.MultiWriter(f, hasher), limited)
	if err != nil {
		return "", err
	}
	if n > maxAssetBytes {
		return "", fmt.Errorf("archivo excede el límite máximo permitido")
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func (s *Service) downloadText(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "DolceDelizia/"+s.cfg.CurrentVersion)

	resp, err := s.checkClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumBytes))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func defaultLauncher(goos string) func(path string) error {
	return func(path string) error {
		switch goos {
		case "windows":
			return exec.Command(path).Start()
		case "darwin":
			return exec.Command("open", path).Start()
		default:
			return exec.Command("xdg-open", path).Start()
		}
	}
}
