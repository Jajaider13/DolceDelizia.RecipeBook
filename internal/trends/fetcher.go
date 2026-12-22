package trends

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	maxFeedBytes  = 8 << 20
	maxImageBytes = 6 << 20
)

// Fetcher descarga feeds, páginas e imágenes públicas con límites de tamaño y tiempo.
type Fetcher struct {
	client    *http.Client
	userAgent string
}

func NewFetcher(allowPrivateHosts bool) *Fetcher {
	dialer := &net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}

	proxyConfigured := os.Getenv("HTTPS_PROXY") != "" || os.Getenv("https_proxy") != "" ||
		os.Getenv("HTTP_PROXY") != "" || os.Getenv("http_proxy") != ""

	if !allowPrivateHosts && !proxyConfigured {
		dialer.Control = func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip := net.ParseIP(host)
			if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
				ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
				return fmt.Errorf("destino de red no permitido: %s", host)
			}
			return nil
		}
	}

	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   8 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		ForceAttemptHTTP2:     true,
	}

	return &Fetcher{
		client: &http.Client{
			Timeout:   25 * time.Second,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return errors.New("demasiadas redirecciones")
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return errors.New("redirección a esquema no permitido")
				}
				return nil
			},
		},
		userAgent: "Mozilla/5.0 (compatible; DolceDeliziaFeedReader/1.0; recetario local)",
	}
}

func parseHTTPURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("URL inválida: %q", raw)
	}
	return u, nil
}

// Get descarga una URL. Con strict=true falla si supera maxBytes; si no, trunca.
func (f *Fetcher) Get(ctx context.Context, rawURL string, maxBytes int64, strict bool) ([]byte, *url.URL, error) {
	u, err := parseHTTPURL(rawURL)
	if err != nil {
		return nil, nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", f.userAgent)
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml;q=0.9, text/html;q=0.8, image/*;q=0.8, */*;q=0.5")
	req.Header.Set("Accept-Language", "es-ES,es;q=0.9,en;q=0.8")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("respuesta HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > maxBytes {
		if strict {
			return nil, nil, fmt.Errorf("el contenido supera el máximo de %d MB", maxBytes>>20)
		}
		data = data[:maxBytes]
	}
	return data, resp.Request.URL, nil
}

// ResolveFeedURL convierte el enlace oficial de un perfil o tablero de Pinterest en su feed RSS.
func (f *Fetcher) ResolveFeedURL(_ context.Context, _ SourceType, raw string) (string, error) {
	u, err := parseHTTPURL(raw)
	if err != nil {
		return "", err
	}
	return resolvePinterest(u)
}

func resolvePinterest(u *url.URL) (string, error) {
	p := strings.TrimSuffix(u.Path, "/")
	if strings.HasSuffix(strings.ToLower(p), ".rss") {
		return u.String(), nil
	}
	var segs []string
	for _, s := range strings.Split(p, "/") {
		if s != "" {
			segs = append(segs, s)
		}
	}
	if len(segs) == 0 {
		return "", errors.New("usa el enlace de un perfil o tablero de Pinterest (pinterest.com/usuario/tablero)")
	}
	out := *u
	out.RawQuery = ""
	out.Fragment = ""
	if len(segs) == 1 {
		out.Path = "/" + segs[0] + "/feed.rss"
	} else {
		out.Path = "/" + segs[0] + "/" + segs[1] + ".rss"
	}
	return out.String(), nil
}

var imageExtByMime = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

// DownloadImage guarda la imagen en dir y devuelve el nombre del archivo.
func (f *Fetcher) DownloadImage(ctx context.Context, rawURL, dir string) (string, error) {
	data, _, err := f.Get(ctx, rawURL, maxImageBytes, true)
	if err != nil {
		return "", err
	}
	ext, ok := imageExtByMime[http.DetectContentType(data)]
	if !ok {
		return "", errors.New("formato de imagen no soportado")
	}

	sum := sha1.Sum([]byte(rawURL))
	filename := "trend_" + hex.EncodeToString(sum[:])[:20] + ext
	full := filepath.Join(dir, filename)

	if _, err := os.Stat(full); err == nil {
		return filename, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return "", err
	}
	return filename, nil
}
