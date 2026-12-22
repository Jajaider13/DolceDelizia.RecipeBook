package units

import (
	"math"
	"strings"
)

var massToG = map[string]float64{
	"mg":     0.001,
	"g":      1,
	"gr":     1,
	"gramo":  1,
	"gramos": 1,
	"kg":     1000,
	"kilo":   1000,
	"kilos":  1000,
}

var volumeToML = map[string]float64{
	"ml":     1,
	"l":      1000,
	"lt":     1000,
	"litro":  1000,
	"litros": 1000,
}

var countUnits = map[string]struct{}{
	"ud":       {},
	"und":      {},
	"u":        {},
	"unidad":   {},
	"unidades": {},
}

var accentReplacer = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"Á", "a", "É", "e", "Í", "i", "Ó", "o", "Ú", "u", "Ü", "u", "Ñ", "n",
)

// NormalizeText limpia espacios, pasa a minúsculas y pliega tildes comunes en español.
func NormalizeText(s string) string {
	return accentReplacer.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// Convert convierte qty desde fromUnit hacia toUnit si ambas pertenecen a una familia compatible.
func Convert(qty float64, fromUnit, toUnit string) (float64, bool) {
	from := NormalizeText(fromUnit)
	to := NormalizeText(toUnit)
	if from == "" || to == "" {
		return 0, false
	}
	if from == to {
		return qty, true
	}

	if fFrom, ok1 := massToG[from]; ok1 {
		if fTo, ok2 := massToG[to]; ok2 {
			return (qty * fFrom) / fTo, true
		}
	}
	if fFrom, ok1 := volumeToML[from]; ok1 {
		if fTo, ok2 := volumeToML[to]; ok2 {
			return (qty * fFrom) / fTo, true
		}
	}
	if _, ok1 := countUnits[from]; ok1 {
		if _, ok2 := countUnits[to]; ok2 {
			return qty, true
		}
	}

	return 0, false
}

func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}
