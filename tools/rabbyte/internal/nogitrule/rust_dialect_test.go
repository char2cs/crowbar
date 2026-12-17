package nogitrule_test

import "testing"

func TestRustDialect(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireFindings(t, scanSource(t, tt.file, tt.content), tt.want)
		})
	}
}
