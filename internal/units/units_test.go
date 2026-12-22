package units

import (
	"math"
	"testing"
)

func TestNormalizeText(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"  Azúcar Glass ", "azucar glass"},
		{"Lácteos", "lacteos"},
		{"Piña", "pina"},
		{"Ü", "u"},
	}
	for _, tc := range cases {
		if got := NormalizeText(tc.in); got != tc.want {
			t.Errorf("NormalizeText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestConvert(t *testing.T) {
	cases := []struct {
		qty    float64
		from   string
		to     string
		want   float64
		wantOK bool
	}{
		{1, "kg", "g", 1000, true},
		{250, "g", "kg", 0.25, true},
		{500, "ml", "l", 0.5, true},
		{1.5, "l", "ml", 1500, true},
		{3, "ud", "unidades", 3, true},
		{2, "paquete", "Paquete", 2, true},
		{1, "paquete", "g", 0, false},
		{200, "g", "ml", 0, false},
	}
	for _, tc := range cases {
		got, ok := Convert(tc.qty, tc.from, tc.to)
		if ok != tc.wantOK {
			t.Errorf("Convert(%v, %q, %q) ok=%v, want %v", tc.qty, tc.from, tc.to, ok, tc.wantOK)
			continue
		}
		if ok && math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("Convert(%v, %q, %q) = %v, want %v", tc.qty, tc.from, tc.to, got, tc.want)
		}
	}
}
