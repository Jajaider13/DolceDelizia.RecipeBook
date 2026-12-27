package updater

import (
	"strconv"
	"strings"
)

// CurrentVersion es la versión empaquetada de la aplicación.
// En compilaciones de release se inyecta con:
// -ldflags "-X DolceDelizia.RecipeBook/internal/updater.CurrentVersion=2.1.0"
var CurrentVersion = "2.0.0"

// DefaultRepo es el repositorio GitHub usado para consultar GitHub Releases.
var DefaultRepo = "Jajaider13/DolceDelizia.RecipeBook"

// CompareVersions compara dos versiones semánticas (ej. "2.0.0" vs "v2.1.0").
// Devuelve -1 si a < b, 0 si a == b, y 1 si a > b.
func CompareVersions(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)

	for i := 0; i < 3; i++ {
		if pa.nums[i] < pb.nums[i] {
			return -1
		}
		if pa.nums[i] > pb.nums[i] {
			return 1
		}
	}

	// Una versión estable (sin sufijo pre-release) es mayor que una pre-release del mismo número.
	if pa.pre != "" && pb.pre == "" {
		return -1
	}
	if pa.pre == "" && pb.pre != "" {
		return 1
	}
	return strings.Compare(pa.pre, pb.pre)
}

type semver struct {
	nums [3]int
	pre  string
}

func parseSemver(raw string) semver {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "v"), "V")
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var pre string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	var nums [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		nums[i] = n
	}
	return semver{nums: nums, pre: pre}
}

// ParseChecksums parsea un archivo checksums.txt en formato sha256sum ("<hex>  <archivo>").
func ParseChecksums(content string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(strings.TrimSpace(fields[0]))
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		if hash != "" && name != "" {
			out[name] = hash
		}
	}
	return out
}

// SelectAsset elige el instalador o paquete apropiado para el sistema operativo actual.
func SelectAsset(assets []ReleaseAsset, goos, _ string) *ReleaseAsset {
	switch goos {
	case "windows":
		for i := range assets {
			lower := strings.ToLower(assets[i].Name)
			if strings.HasSuffix(lower, ".exe") && strings.Contains(lower, "installer") {
				return &assets[i]
			}
		}
		for i := range assets {
			if strings.HasSuffix(strings.ToLower(assets[i].Name), ".exe") {
				return &assets[i]
			}
		}
	case "darwin":
		for i := range assets {
			lower := strings.ToLower(assets[i].Name)
			if strings.HasSuffix(lower, ".dmg") {
				return &assets[i]
			}
		}
		for i := range assets {
			lower := strings.ToLower(assets[i].Name)
			if strings.HasSuffix(lower, ".zip") && (strings.Contains(lower, "mac") || strings.Contains(lower, "darwin")) {
				return &assets[i]
			}
		}
	default:
		for i := range assets {
			lower := strings.ToLower(assets[i].Name)
			if strings.HasSuffix(lower, ".appimage") || strings.HasSuffix(lower, ".tar.gz") {
				return &assets[i]
			}
		}
	}
	return nil
}
