package nogitrule_test

import "testing"

func TestLexer(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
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
