package contrastrule_test

import "testing"

func TestPairs(t *testing.T) {
	tests := []struct {
		name string
		css  string
		want string
	}{
		{name: "every bound token is exempt", css: theme("  --syntax-variable: #eeeeee;\n  --syntax-punctuation: #eeeeee;\n  --syntax-operator: #eeeeee;\n  --syntax-error: #eeeeee;\n  --syntax-markdown-strikethrough: #eeeeee;\n  --syntax-markdown-quote: #eeeeee;\n", "  --syntax-variable: #111111;\n")},
		{name: "markdown tokens are dedicated", css: theme("  --syntax-markdown-heading: #eeeeee;\n", ""), want: "light --syntax-markdown-heading"},
		{name: "other custom properties are not judged", css: theme("  --brand: #eeeeee;\n", "")},
		{name: "every pair is reported once per theme", css: theme("  --syntax-a: #eeeeee;\n  --syntax-b: #eeeeee;\n", ""), want: "light --syntax-b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFindings(t, runCSS(t, tt.css), tt.want)
		})
	}
}
