package walk_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

func writeTree(
	t *testing.T,
	files []string,
) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func relative(
	t *testing.T,
	root string,
	paths []string,
) (rels []string) {
	t.Helper()
	for _, path := range paths {
		found, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, filepath.ToSlash(found))
	}
	return rels
}

func acceptAll(string) bool {
	return true
}

func assertWalk(
	t *testing.T,
	files []string,
	accept func(string) bool,
	want []string,
) {
	t.Helper()
	root := writeTree(t, files)
	got, err := walk.Files([]string{root}, accept)
	if err != nil {
		t.Fatal(err)
	}
	if rels := relative(t, root, got); !slices.Equal(rels, want) {
		t.Errorf("got %v want %v", rels, want)
	}
}

func TestFiles(t *testing.T) {
	tests := []struct {
		name   string
		files  []string
		accept func(string) bool
		want   []string
	}{
		{name: "sorted", files: []string{"b.rs", "a.rs", "sub/c.rs"}, accept: acceptAll, want: []string{"a.rs", "b.rs", "sub/c.rs"}},
		{
			name:   "skipped directories",
			files:  []string{"node_modules/a.ts", "target/a.rs", "dist/a.js", "vendor/a.go", "testdata/a.rs", ".git/a", ".hidden/a.go", "src/a.rs"},
			accept: acceptAll,
			want:   []string{"src/a.rs"},
		},
		{name: "workflows directory is walked", files: []string{".github/ci.yml"}, accept: acceptAll, want: []string{".github/ci.yml"}},
		{name: "lockfiles", files: []string{"Cargo.lock", "bun.lock", "pnpm-lock.yaml", "block.ts"}, accept: acceptAll, want: []string{"block.ts"}},
		{name: "suffixes", files: []string{"a.go", "b.ts", "c.rs"}, accept: walk.Suffix(".go", ".ts"), want: []string{"a.go", "b.ts"}},
		{name: "no match", files: []string{"a.go"}, accept: walk.Suffix(".rs"), want: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertWalk(t, test.files, test.accept, test.want)
		})
	}
}

func TestFilesRootNamedTestdataIsWalked(t *testing.T) {
	root := filepath.Join(writeTree(t, []string{"testdata/t.go"}), "testdata")
	got, err := walk.Files([]string{root}, walk.Suffix(".go"))
	if err != nil || len(got) != 1 {
		t.Errorf("got %v err %v", got, err)
	}
}

func TestFilesSeveralRoots(t *testing.T) {
	first := writeTree(t, []string{"a.go"})
	second := writeTree(t, []string{"b.go"})
	got, err := walk.Files([]string{second, first}, acceptAll)
	if err != nil || len(got) != 2 {
		t.Errorf("got %v err %v", got, err)
	}
}

func TestGoFiles(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{
			name:  "keeps vendor target dist and testdata packages",
			files: []string{"vendor/a.go", "target/a.go", "dist/a.go", "testdata/a.go", "src/a.go", "src/a.rs"},
			want:  []string{"dist/a.go", "src/a.go", "target/a.go", "testdata/a.go", "vendor/a.go"},
		},
		{
			name:  "skips hidden and node_modules",
			files: []string{"node_modules/a.go", ".hidden/a.go", "src/a.go"},
			want:  []string{"src/a.go"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertGoWalk(t, test.files, test.want)
		})
	}
}

func assertGoWalk(
	t *testing.T,
	files []string,
	want []string,
) {
	t.Helper()
	root := writeTree(t, files)
	got, err := walk.GoFiles([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if rels := relative(t, root, got); !slices.Equal(rels, want) {
		t.Errorf("got %v want %v", rels, want)
	}
}

func TestFilesMissingRoot(t *testing.T) {
	_, err := walk.Files([]string{filepath.Join(t.TempDir(), "absent")}, acceptAll)
	if err == nil {
		t.Error("expected error")
	}
}

func gitRun(
	t *testing.T,
	dir string,
	args ...string,
) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestFilesInGitRepo(t *testing.T) {
	root := writeTree(t, []string{"tracked.ts", "ignored.gen.ts", "untracked.ts", "sub/ignored.gen.ts", "sub/keep.ts"})
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.gen.ts\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "add", "-f", "tracked.ts")
	got, err := walk.Files([]string{root}, walk.Suffix(".ts"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sub/keep.ts", "tracked.ts", "untracked.ts"}
	if rels := relative(t, root, got); !slices.Equal(rels, want) {
		t.Errorf("got %v want %v", rels, want)
	}
}

func TestFilesInGitSubdirectory(t *testing.T) {
	root := writeTree(t, []string{"app/a.ts", "app/b.gen.ts"})
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.gen.ts\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "init", "-q")
	got, err := walk.Files([]string{filepath.Join(root, "app")}, walk.Suffix(".ts"))
	if err != nil {
		t.Fatal(err)
	}
	if rels := relative(t, root, got); !slices.Equal(rels, []string{"app/a.ts"}) {
		t.Errorf("got %v", rels)
	}
}
