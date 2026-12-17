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
			name:    "rust quote char literal is skipped",
			file:    "a.rs",
			content: "let _ = '\"';\nstruct Branch;\n",
			want:    []string{"a.rs:2  rule 17  identifier Branch names the git concept Branch" + suffix},
		},
		{
			name:    "rust escaped char literal is skipped",
			file:    "a.rs",
			content: "let _ = '\\'';\nstruct Rebase;\n",
			want:    []string{"a.rs:2  rule 17  identifier Rebase names the git concept Rebase" + suffix},
		},
		{
			name:    "rust raw string with hashes hides its content",
			file:    "a.rs",
			content: "let _ = r##\"Branch \"# still\"##;\nstruct Worktrees;\n",
			want:    []string{"a.rs:2  rule 17  identifier Worktrees names the git concept Worktree" + suffix},
		},
		{
			name:    "rust byte string hides its content",
			file:    "a.rs",
			content: "let _ = b\"Branch\";\nlet _ = br#\"Rebase\"#;\nstruct PullRequest;\n",
			want:    []string{"a.rs:3  rule 17  identifier PullRequest names the git concept PullRequest" + suffix},
		},
		{
			name:    "rust raw identifier reports the name after the prefix",
			file:    "a.rs",
			content: "let r#Branch = 1;\nlet r#type = 2;\nstruct Rebase;\n",
			want: []string{
				"a.rs:1  rule 17  identifier Branch names the git concept Branch" + suffix,
				"a.rs:3  rule 17  identifier Rebase names the git concept Rebase" + suffix,
			},
		},
		{
			name:    "rust nested block comment hides its content",
			file:    "a.rs",
			content: "/* Branch /* Rebase */ Worktree */\nstruct RepoIDs;\n",
			want:    []string{"a.rs:2  rule 17  identifier RepoIDs names the git concept RepoID" + suffix},
		},
		{
			name:    "ts block comment ends at the first terminator",
			file:    "a.ts",
			content: "/* Branch /* Rebase */ Worktree */\n",
			want:    []string{"a.ts:1  rule 17  identifier Worktree names the git concept Worktree" + suffix},
		},
		{
			name:    "ts template literal spans lines",
			file:    "a.ts",
			content: "const a = `Branch\nRebase ${1}`;\nconst Worktree = 1;\n",
			want:    []string{"a.ts:3  rule 17  identifier Worktree names the git concept Worktree" + suffix},
		},
		{
			name:    "tsx apostrophe does not swallow the next line",
			file:    "a.tsx",
			content: "const a = <p>don't</p>;\nconst Branch = 1;\n",
			want:    []string{"a.tsx:2  rule 17  identifier Branch names the git concept Branch" + suffix},
		},
		{
			name:    "ts line comment hides its content",
			file:    "a.ts",
			content: "// Branch\nconst a = 'Rebase';\n",
			want:    nil,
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
