package contrastrule_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/contrastrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

const (
	themeHead = ":root {\n  --background: #ffffff;\n  --destructive: #b8422c;\n"
	themeMid  = "}\n.dark {\n  --background: #000000;\n  --destructive: #f1a493;\n  --destructive-foreground: #3b211c;\n"
	themeTail = "}\n"
)

func theme(
	light string,
	dark string,
) string {
	return themeHead + light + themeMid + dark + themeTail
}

func runCSS(
	t *testing.T,
	css string,
) []string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "theme.css"), []byte(css), 0o600); err != nil {
		t.Fatal(err)
	}
	findings, err := contrastrule.Run([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	return finding.Strings(findings)
}

func assertFindings(
	t *testing.T,
	lines []string,
	want string,
) {
	t.Helper()
	joined := strings.Join(lines, "\n")
	if want == "" && joined != "" {
		t.Errorf("got %v want none", lines)
	}
	if want != "" && !strings.Contains(joined, want) {
		t.Errorf("got %v want a line containing %q", lines, want)
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		css  string
		want string
	}{
		{name: "clean theme", css: theme("  --syntax-keyword: #000000;\n", "  --syntax-keyword: #ffffff;\n")},
		{name: "light syntax token too pale", css: theme("  --syntax-keyword: #eeeeee;\n", "  --syntax-keyword: #ffffff;\n"), want: "light --syntax-keyword: contrast 1.16 against #ffffff is below 4.5"},
		{name: "dark syntax token too dim", css: theme("  --syntax-keyword: #000000;\n", "  --syntax-keyword: #111111;\n"), want: "dark --syntax-keyword: contrast 1.11"},
		{name: "dark inherits a light only token", css: theme("  --syntax-keyword: #000000;\n", ""), want: "dark --syntax-keyword"},
		{name: "bound syntax tokens are not judged", css: theme("  --syntax-comment: #eeeeee;\n", "  --syntax-comment: #111111;\n")},
		{name: "destructive fill with weak light text", css: strings.Replace(theme("", ""), "#b8422c", "#ffd0c8", 1), want: "light destructive fill"},
		{name: "destructive fill with weak dark text", css: strings.Replace(theme("", ""), "#3b211c", "#f1a493", 1), want: "dark destructive fill"},
		{name: "unreadable color", css: theme("  --syntax-keyword: color-mix(in oklch, red, blue);\n", ""), want: "is not a color the check can read"},
		{name: "stylesheet without both themes is skipped", css: ":root {\n  --background: #ffffff;\n  --syntax-keyword: #eeeeee;\n}\n"},
		{name: "light is judged against white and not the page tint", css: strings.Replace(theme("  --syntax-keyword: #767676;\n", "  --syntax-keyword: #ffffff;\n"), "--background: #ffffff", "--background: #808080", 1)},
		{name: "line of the foreground is reported", css: theme("  --syntax-keyword: #eeeeee;\n", ""), want: "theme.css:4  rule 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFindings(t, runCSS(t, tt.css), tt.want)
		})
	}
}

func TestRunMissingRoot(t *testing.T) {
	if _, err := contrastrule.Run([]string{filepath.Join(t.TempDir(), "absent")}); err == nil {
		t.Error("expected an error")
	}
}
