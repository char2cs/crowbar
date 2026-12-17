package nogitrule_test

import "testing"

func TestScriptDialect(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
		{
			name:    "ts template literal spans lines",
			file:    "a.ts",
			content: "const a = `Branch\nRebase ${1}`;\nconst Worktree = 1;\n",
			want:    []string{"a.ts:3  rule 17  identifier Worktree names the git concept Worktree" + suffix},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireFindings(t, scanSource(t, tt.file, tt.content), tt.want)
		})
	}
}
