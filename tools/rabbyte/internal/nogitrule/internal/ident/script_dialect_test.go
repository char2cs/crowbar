package ident_test

import "testing"

func TestScriptDialect(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
		{name: "ts template literal spans lines", file: "a.ts", content: "const a = `Branch\nRebase ${1}`;\nconst Worktree = 1;\n", want: []string{"Worktree:3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireWords(t, tt.file, tt.content, tt.want)
		})
	}
}
