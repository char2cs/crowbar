package contrastrule_test

import "testing"

func TestScopeResolution(t *testing.T) {
	tests := []struct {
		name string
		css  string
		want string
	}{
		{name: "alias follows within the dark theme", css: theme("  --syntax-keyword: #000000;\n  --fg: #000000;\n", "  --syntax-keyword: var(--fg);\n  --fg: #ffffff;\n")},
		{name: "alias falls back to the light value", css: theme("  --syntax-keyword: var(--fg);\n  --fg: #000000;\n", "  --fg: #ffffff;\n")},
		{name: "alias to an unknown token", css: theme("  --syntax-keyword: var(--nowhere);\n", ""), want: "is not a color the check can read"},
		{name: "alias loop", css: theme("  --syntax-keyword: var(--other);\n  --other: var(--syntax-keyword);\n", ""), want: "is not a color the check can read"},
		{name: "last declaration wins", css: theme("  --syntax-keyword: #eeeeee;\n  --syntax-keyword: #000000;\n", "  --syntax-keyword: #ffffff;\n")},
		{name: "nested selectors are not the base scopes", css: theme("", "") + ".dark[data-platform='ios'] {\n  --background: #ffffff;\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFindings(t, runCSS(t, tt.css), tt.want)
		})
	}
}
