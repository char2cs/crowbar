package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/script"
)

func TestFrontmatter(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []int
	}{
		{name: "no fence", src: "// x\n"},
		{name: "comment in the fence", src: "---\n// x\nconst a = 1\n---\n<div />\n", want: []int{2}},
		{name: "markup after the fence is left", src: "---\nconst a = 1\n---\n// x\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, script.Frontmatter(cursor.New([]byte(tt.src))), tt.want)
		})
	}
}
