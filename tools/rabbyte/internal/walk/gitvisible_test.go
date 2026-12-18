package walk_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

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

func TestFilesGitVisible(t *testing.T) {
	tests := []struct {
		name    string
		files   []string
		tracked string
		sub     string
		want    []string
	}{
		{
			name:    "repo root keeps tracked and untracked, drops ignored",
			files:   []string{"tracked.ts", "ignored.gen.ts", "untracked.ts", "sub/ignored.gen.ts", "sub/keep.ts"},
			tracked: "tracked.ts",
			want:    []string{"sub/keep.ts", "tracked.ts", "untracked.ts"},
		},
		{
			name:  "subdirectory root drops ignored",
			files: []string{"app/a.ts", "app/b.gen.ts"},
			sub:   "app",
			want:  []string{"app/a.ts"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := ignoringRepo(t, tt.files, tt.tracked)
			got, err := walk.Files([]string{filepath.Join(root, tt.sub)}, walk.Suffix(".ts"))
			requireNoError(t, err)
			requireFiles(t, relative(t, root, got), tt.want)
		})
	}
}

func ignoringRepo(
	t *testing.T,
	files []string,
	tracked string,
) string {
	t.Helper()
	root := writeTree(t, files)
	requireNoError(t, os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.gen.ts\n"), 0o600))
	gitRun(t, root, "init", "-q")
	if tracked != "" {
		gitRun(t, root, "add", "-f", tracked)
	}
	return root
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func requireFiles(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
