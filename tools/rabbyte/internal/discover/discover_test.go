package discover_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/discover"
)

func writeFile(
	t *testing.T,
	path string,
) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeTree(
	t *testing.T,
	files []string,
) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range files {
		writeFile(t, filepath.Join(root, name))
	}
	return root
}

func relative(
	root string,
	paths []string,
) (rels []string) {
	for _, path := range paths {
		rels = append(rels, strings.TrimPrefix(path, root+string(filepath.Separator)))
	}
	return rels
}

func acceptAll(string) bool {
	return true
}

func assertFiles(
	t *testing.T,
	files []string,
	want []string,
) {
	t.Helper()
	root := writeTree(t, files)
	got, err := discover.Files([]string{root}, acceptAll)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(relative(root, got), want) {
		t.Errorf("got %v want %v", relative(root, got), want)
	}
}

func TestFiles(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{name: "plain files sorted", files: []string{"b.rs", "a.rs", "sub/c.rs"}, want: []string{"a.rs", "b.rs", "sub/c.rs"}},
		{name: "skipped directories", files: []string{"node_modules/a.ts", "target/a.rs", "dist/a.js", "vendor/a.go", "testdata/a.rs", ".git/a", "src/a.rs"}, want: []string{"src/a.rs"}},
		{name: "hidden directories other than git are walked", files: []string{".github/ci.yml"}, want: []string{".github/ci.yml"}},
		{name: "lockfiles", files: []string{"Cargo.lock", "bun.lock", "pnpm-lock.yaml", "block.ts"}, want: []string{"block.ts"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertFiles(t, test.files, test.want)
		})
	}
}

func onlyRust(path string) bool {
	return strings.HasSuffix(path, ".rs")
}

func TestFilesAccept(t *testing.T) {
	root := writeTree(t, []string{"a.rs", "b.md"})
	got, err := discover.Files([]string{root}, onlyRust)
	if err != nil || len(got) != 1 {
		t.Errorf("got %v err %v", got, err)
	}
}

func TestFilesMissingRoot(t *testing.T) {
	_, err := discover.Files([]string{filepath.Join(t.TempDir(), "absent")}, acceptAll)
	if err == nil {
		t.Error("expected error")
	}
}
