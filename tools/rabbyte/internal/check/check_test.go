package check_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/check"
)

const violations = `package utils

import "context"

// comment
type A struct{}
type B struct{}

var counter = 1

func init() {}

func Both(a int, ctx context.Context, flag bool) (int, error) {
	if a > 0 && flag || a < 0 {
		if a > 1 {
			for {
				panic("x")
			}
		}
	} else {
		return 0, nil
	}
	return 0, nil
}
`

func writeFixture(
	t *testing.T,
	name string,
	src string,
) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunGolden(t *testing.T) {
	dir := writeFixture(t, "bad.go", violations)
	findings, err := check.Run("go", check.Options{}, []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, found := range findings {
		lines = append(lines, strings.ReplaceAll(found.String(), dir+"/", ""))
	}
	want, err := os.ReadFile(filepath.Join("testdata", "go.golden"))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(lines, "\n") + "\n"
	if got != string(want) {
		t.Errorf("golden mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunUnknownCheck(t *testing.T) {
	_, err := check.Run("rust", check.Options{}, []string{"."})
	if !errors.Is(err, check.ErrUnknownCheck) {
		t.Errorf("err = %v, want ErrUnknownCheck", err)
	}
}

func TestRunMissingRoot(t *testing.T) {
	_, err := check.Run("go", check.Options{}, []string{filepath.Join(t.TempDir(), "absent")})
	if err == nil {
		t.Error("expected error")
	}
}

func writeTree(
	t *testing.T,
	files map[string]string,
) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestRunDispatchesEveryCheck(t *testing.T) {
	allow := writeTree(t, map[string]string{"allow.txt": "internal/x/x.go Rebase\n"})
	tests := []struct {
		name    string
		check   string
		options check.Options
		files   map[string]string
		want    int
	}{
		{
			name:  "tree reports unexpected directories",
			check: "tree",
			files: map[string]string{"go.mod": "module example.com/m\n", "internal/engine/other/a.go": "package other\n"},
			want:  1,
		},
		{
			name:  "layers reports an upward import",
			check: "layers",
			files: map[string]string{
				"go.mod":                      "module example.com/m\n",
				"internal/domain/space/a.go":  "package space\n\nimport _ \"example.com/m/internal/core/paths\"\n",
				"internal/core/paths/path.go": "package paths\n",
			},
			want: 1,
		},
		{
			name:  "nogit reports a git identifier",
			check: "nogit",
			files: map[string]string{"go.mod": "module example.com/m\n", "internal/x/x.go": "package x\n\nfunc Rebase() {}\n"},
			want:  1,
		},
		{
			name:    "nogit honours the allowlist",
			check:   "nogit",
			options: check.Options{Allowlist: filepath.Join(allow, "allow.txt")},
			files:   map[string]string{"go.mod": "module example.com/m\n", "internal/x/x.go": "package x\n\nfunc Rebase() {}\n"},
		},
		{
			name:  "folders reports a crowded folder",
			check: "folders",
			files: map[string]string{"a/a.go": "x", "a/b.go": "x", "a/c.go": "x", "a/d.go": "x", "a/e.go": "x", "a/f.go": "x", "a/g.go": "x", "a/h.go": "x"},
			want:  1,
		},
		{
			name:  "crossfolder reports an escaping import",
			check: "crossfolder",
			files: map[string]string{"app/a.ts": "import x from \"../api/x\";\n"},
			want:  1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertFindingCount(t, test.check, test.options, test.files, test.want)
		})
	}
}

func assertFindingCount(
	t *testing.T,
	name string,
	options check.Options,
	files map[string]string,
	want int,
) {
	t.Helper()
	findings, err := check.Run(name, options, []string{writeTree(t, files)})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != want {
		t.Errorf("findings = %d want %d: %v", len(findings), want, findings)
	}
}

func TestRunTreeCompleteReportsMissingDirectories(t *testing.T) {
	root := writeTree(t, map[string]string{"go.mod": "module example.com/m\n", "internal/engine/other/a.go": "package other\n"})
	findings, err := check.Run("tree", check.Options{Complete: true}, []string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) <= 1 {
		t.Errorf("findings = %d want more than 1", len(findings))
	}
}

func TestRunMissingAllowlist(t *testing.T) {
	root := writeTree(t, map[string]string{"go.mod": "module example.com/m\n", "internal/x/x.go": "package x\n"})
	options := check.Options{Allowlist: filepath.Join(root, "absent.txt")}
	if _, err := check.Run("nogit", options, []string{root}); err == nil {
		t.Error("expected error")
	}
}

func assertRequiresModule(
	t *testing.T,
	name string,
) {
	t.Helper()
	root := writeTree(t, map[string]string{"internal/x/x.go": "package x\n"})
	if _, err := check.Run(name, check.Options{}, []string{root}); err == nil {
		t.Error("expected error")
	}
}

func TestRunRequiresModule(t *testing.T) {
	for _, name := range []string{"tree", "layers"} {
		t.Run(name, func(t *testing.T) {
			assertRequiresModule(t, name)
		})
	}
}
