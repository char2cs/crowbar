package contrastrule_test

import "testing"

func TestOklchConversion(t *testing.T) {
	tests := []struct {
		name  string
		light string
		want  string
	}{
		{name: "white has no contrast with white", light: "oklch(1 0 0)", want: "contrast 1.00"},
		{name: "black is the strongest", light: "oklch(0 0 0)"},
		{name: "mid grey sits just under the bar", light: "oklch(0.65 0 0)", want: "contrast 3."},
		{name: "darker grey clears the bar", light: "oklch(0.55 0 0)"},
		{name: "coloured token keeps its lightness", light: "oklch(0.575 0.123 34.2)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			css := theme("  --syntax-keyword: "+tt.light+";\n", "  --syntax-keyword: #ffffff;\n")
			assertFindings(t, runCSS(t, css), tt.want)
		})
	}
}
