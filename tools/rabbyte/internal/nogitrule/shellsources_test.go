package nogitrule_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/allowlist"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/nogitrule"
)

func TestShellSourcesSelection(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"src/a.ts":    "const Branch = 1;\n",
		"src/b.go":    "package b\nvar Branch = 1\n",
		"src/c.md":    "Branch\n",
		"src/d.tsx":   "const Rebase = 1;\n",
		"src/e.rs":    "struct Worktree;\n",
		"src/f.ts.gz": "Branch\n",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	allowed, err := allowlist.Parse("src/d.tsx Rebase\n")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	findings, err := nogitrule.Run([]string{"."}, allowed)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"src/a.ts:1  rule 17  identifier Branch names the git concept Branch" + suffix,
		"src/e.rs:1  rule 17  identifier Worktree names the git concept Worktree" + suffix,
	}
	if got := finding.Strings(findings); !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestShellSourcesMissingRoot(t *testing.T) {
	allowed, err := allowlist.Parse("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := nogitrule.Run([]string{filepath.Join(t.TempDir(), "absent")}, allowed); err == nil {
		t.Error("expected error")
	}
}
