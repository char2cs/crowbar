package ident_test

import "testing"

func TestLexer(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
		{name: "tsx apostrophe does not swallow the next line", file: "a.tsx", content: "const a = <p>don't</p>;\nconst Branch = 1;\n", want: []string{"Branch:2"}},
		{name: "ts line comment hides its content", file: "a.ts", content: "// Branch\nconst a = 'Rebase';\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireWords(t, tt.file, tt.content, tt.want)
		})
	}
}
