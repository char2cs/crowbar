package contrastrule_test

import "testing"

func TestColorSyntaxes(t *testing.T) {
	tests := []struct {
		name  string
		light string
		want  string
	}{
		{name: "long hex", light: "#000000"},
		{name: "short hex", light: "#000"},
		{name: "hex with alpha", light: "#000000ff"},
		{name: "upper case hex", light: "#0A0A0A"},
		{name: "pale short hex", light: "#eee", want: "contrast 1.16"},
		{name: "bad hex length", light: "#0000", want: "not a color"},
		{name: "bad hex digits", light: "#zzzzzz", want: "not a color"},
		{name: "oklch black", light: "oklch(0 0 0)"},
		{name: "oklch percent lightness", light: "oklch(10% 0 0)"},
		{name: "oklch alpha is ignored", light: "oklch(0 0 0 / 0.5)"},
		{name: "oklch too few fields", light: "oklch(0 0)", want: "not a color"},
		{name: "oklch bad number", light: "oklch(a b c)", want: "not a color"},
		{name: "oklch unclosed", light: "oklch(0 0 0", want: "not a color"},
		{name: "named color", light: "red", want: "not a color"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			css := theme("  --syntax-keyword: "+tt.light+";\n", "  --syntax-keyword: #ffffff;\n")
			assertFindings(t, runCSS(t, css), tt.want)
		})
	}
}
