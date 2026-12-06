package lexer_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
)

func TestWIT(t *testing.T) {
	Run(t, lexer.WIT, []Case{
		{Name: "line comment", Src: "package a:b@1.0.0;\n// x\ninterface i {}\n", Want: []int{2}},
		{Name: "doc comment", Src: "/// doc\nrecord r {}\n", Want: []int{1}},
		{Name: "block comment", Src: "/* a\nb */\nrecord r {}\n", Want: []int{1}},
		{Name: "trailing comment", Src: "record r {} // x\n", Want: []int{1}},
		{Name: "marker in string", Src: "@since(version = \"//x\")\nrecord r {}\n"},
		{Name: "no comments", Src: "package a:b@1.0.0;\n"},
	})
}
