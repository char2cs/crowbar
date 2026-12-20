package folderrule_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
)

func TestRunReportsGroupingFolders(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		marker string
		want   int
	}{
		{name: "empty grouping folder", dir: "group/a", want: 1},
		{name: "two levels of grouping", dir: "outer/inner/a", want: 2},
		{name: "internal is allowed", dir: "internal/a"},
		{name: "src is allowed", dir: "src/a"},
		{name: "crates is allowed", dir: "crates/a"},
		{name: "go module root is allowed", dir: "group/a", marker: "group/go.mod"},
		{name: "cargo workspace is allowed", dir: "group/a", marker: "group/Cargo.toml"},
		{name: "package root is allowed", dir: "group/a", marker: "group/package.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertGrouping(t, tt.dir, tt.marker, tt.want)
		})
	}
}

func assertGrouping(
	t *testing.T,
	dir string,
	marker string,
	want int,
) {
	t.Helper()
	root := t.TempDir()
	crowd(t, root, dir, numbered(2, ".go"))
	if marker != "" {
		mark(t, filepath.Join(root, filepath.FromSlash(marker)))
	}
	findings, err := folderrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != want {
		t.Fatalf("got %d findings %v want %d", len(findings), findings, want)
	}
	for _, found := range findings {
		if !strings.Contains(found.Message, "groups sub-folders") {
			t.Errorf("message = %q", found.Message)
		}
	}
}

func mark(
	t *testing.T,
	path string,
) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}
