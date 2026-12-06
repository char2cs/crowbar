package lexer_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
)

func TestGoMod(t *testing.T) {
	Run(t, lexer.GoMod, []Case{
		{Name: "indirect marker", Src: "require (\n\texample.com/a v1.0.0 // indirect\n)\n", Want: []int{2}},
		{Name: "line comment", Src: "module example.com/m\n\n// x\ngo 1.26\n", Want: []int{3}},
		{Name: "no comments", Src: "module example.com/m\n\ngo 1.26\n"},
	})
}
