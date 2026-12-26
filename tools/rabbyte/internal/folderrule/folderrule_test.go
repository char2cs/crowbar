package folderrule_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
)

func crowd(
	t *testing.T,
	root string,
	dir string,
	names []string,
) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(dir))
	if err := os.MkdirAll(full, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(full, name), []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func numbered(
	count int,
	suffix string,
) (names []string) {
	for index := range count {
		names = append(names, strings.Repeat("a", index+1)+suffix)
	}
	return names
}

func TestRunAllowsTheLimit(t *testing.T) {
	assertFindings(t, "pkg", numbered(7, ".go"), 0)
}

func TestRunReportsTheFolderWithItsCount(t *testing.T) {
	root := t.TempDir()
	crowd(t, root, "deep", numbered(8, ".rs"))
	findings, err := folderrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || !strings.HasSuffix(findings[0].Path, filepath.Join("deep")) {
		t.Fatalf("findings = %v", findings)
	}
	if !strings.Contains(findings[0].Message, "8 source files") {
		t.Errorf("message = %q", findings[0].Message)
	}
}

func TestRunMissingRoot(t *testing.T) {
	if _, err := folderrule.Run([]string{filepath.Join(t.TempDir(), "absent")}); err == nil {
		t.Error("expected error")
	}
}

func assertFindings(
	t *testing.T,
	dir string,
	names []string,
	want int,
) {
	t.Helper()
	root := t.TempDir()
	crowd(t, root, dir, names)
	assertRootFindings(t, root, want)
}

func TestRunReportsSingleFileFolders(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		suffix string
		count  int
		want   int
	}{
		{name: "one go file", dir: "pkg", suffix: ".go", count: 1, want: 1},
		{name: "one rust file", dir: "pkg", suffix: ".rs", count: 1, want: 1},
		{name: "two files", dir: "pkg", suffix: ".go", count: 2},
		{name: "one test file is not a source", dir: "pkg", suffix: "_test.go", count: 1},
		{name: "one markdown file is not a source", dir: "pkg", suffix: ".md", count: 1},
		{name: "testdata is skipped", dir: "testdata", suffix: ".go", count: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFindings(t, tt.dir, numbered(tt.count, tt.suffix), tt.want)
		})
	}
}

func TestRunSkipsExternalLibrariesBelowAScannedRoot(t *testing.T) {
	tests := []struct {
		name  string
		dir   string
		count int
		want  int
	}{
		{name: "single file in gradient", dir: "desktop/crates/gradient/src", count: 1},
		{name: "single file in themepicker", dir: "desktop/crates/themepicker/src", count: 1},
		{name: "crowded gradient", dir: "desktop/crates/gradient/src", count: 8},
		{name: "single file in another crate", dir: "desktop/crates/webview/src", count: 1, want: 1},
		{name: "single file in a namesake crate", dir: "desktop/crates/gradient-kit/src", count: 1, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "app")
			crowd(t, root, tt.dir, numbered(tt.count, ".rs"))
			mark(t, filepath.Join(root, "desktop", "Cargo.toml"))
			mark(t, filepath.Join(root, filepath.FromSlash(tt.dir), "..", "Cargo.toml"))
			assertRootFindings(t, root, tt.want)
		})
	}
}

func assertRootFindings(
	t *testing.T,
	root string,
	want int,
) {
	t.Helper()
	findings, err := folderrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != want {
		t.Errorf("got %d findings %v want %d", len(findings), findings, want)
	}
}

func TestRunReportsBucketFolders(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want int
	}{
		{name: "role folder", dir: "pkg/role", want: 1},
		{name: "util folder", dir: "pkg/util", want: 1},
		{name: "transcript rows", dir: "pkg/transcript/rows"},
		{name: "testkit", dir: "pkg/testkit"},
		{name: "testdata other is skipped", dir: "pkg/testdata/other"},
		{name: "three internal levels", dir: "internal/a/internal/b/internal/c"},
		{name: "four internal levels", dir: "internal/a/internal/b/internal/c/internal/d", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertStructural(t, tt.dir, tt.want)
		})
	}
}

func structural(findings []finding.Finding) (count int) {
	for _, found := range findings {
		if strings.Contains(found.Message, "bucket") || strings.Contains(found.Message, "internal levels") {
			count++
		}
	}
	return count
}

func assertStructural(
	t *testing.T,
	dir string,
	want int,
) {
	t.Helper()
	root := t.TempDir()
	crowd(t, root, dir, numbered(2, ".go"))
	findings, err := folderrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if got := structural(findings); got != want {
		t.Errorf("got %d structure findings %v want %d", got, findings, want)
	}
}
