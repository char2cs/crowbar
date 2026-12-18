package folderrule_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	assertFindings(t, "pkg", numbered(6, ".go"), 0)
}

func TestRunReportsTheFolderWithItsCount(t *testing.T) {
	root := t.TempDir()
	crowd(t, root, "pkg/deep", numbered(8, ".rs"))
	findings, err := folderrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || !strings.HasSuffix(findings[0].Path, filepath.Join("pkg", "deep")) {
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
	findings, err := folderrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != want {
		t.Errorf("got %d findings %v want %d", len(findings), findings, want)
	}
}
