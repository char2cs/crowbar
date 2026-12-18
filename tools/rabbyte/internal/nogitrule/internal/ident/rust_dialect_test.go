package ident_test

import "testing"

func TestRustDialect(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
		{name: "rust quote char literal is skipped", file: "a.rs", content: "let _ = '\"';\nstruct Branch;\n", want: []string{"Branch:2"}},
		{name: "rust escaped char literal is skipped", file: "a.rs", content: "let _ = '\\'';\nstruct Rebase;\n", want: []string{"Rebase:2"}},
		{name: "rust raw string with hashes hides its content", file: "a.rs", content: "let _ = r##\"Branch \"# still\"##;\nstruct Worktrees;\n", want: []string{"Worktrees:2"}},
		{name: "rust byte string hides its content", file: "a.rs", content: "let _ = b\"Branch\";\nlet _ = br#\"Rebase\"#;\nstruct PullRequest;\n", want: []string{"PullRequest:3"}},
		{name: "rust raw identifier reports the name after the prefix", file: "a.rs", content: "let r#Branch = 1;\nlet r#type = 2;\nstruct Rebase;\n", want: []string{"Branch:1", "Rebase:3"}},
		{name: "rust nested block comment hides its content", file: "a.rs", content: "/* Branch /* Rebase */ Worktree */\nstruct RepoIDs;\n", want: []string{"RepoIDs:2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireWords(t, tt.file, tt.content, tt.want)
		})
	}
}
