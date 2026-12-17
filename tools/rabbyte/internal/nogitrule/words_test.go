package nogitrule_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/allowlist"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/findingtest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/nogitrule"
)

func scanSource(
	t *testing.T,
	name string,
	content string,
) []string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	allowed, err := allowlist.Parse("")
	if err != nil {
		t.Fatal(err)
	}
	findings, err := nogitrule.Run([]string{root}, allowed)
	if err != nil {
		t.Fatal(err)
	}
	return findingtest.Lines(findings, root)
}

func TestWords(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
		{
			name:    "rust lifetime does not open a char literal",
			file:    "a.rs",
			content: "fn open<'a>(x: &'a str) {}\nstruct Branch;\n",
			want:    []string{"a.rs:2  rule 17  identifier Branch names the git concept Branch" + suffix},
		},
		{
			name:    "ts block comment ends at the first terminator",
			file:    "a.ts",
			content: "/* Branch /* Rebase */ Worktree */\n",
			want:    []string{"a.ts:1  rule 17  identifier Worktree names the git concept Worktree" + suffix},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireFindings(t, scanSource(t, tt.file, tt.content), tt.want)
		})
	}
}

func requireFindings(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
