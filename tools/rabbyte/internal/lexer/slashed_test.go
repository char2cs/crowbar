package lexer_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
)

func slashedWithHash(src []byte) []int {
	return lexer.Slashed(src, "#")
}

func TestSlashed(t *testing.T) {
	Run(t, slashedWithHash, []Case{
		{Name: "custom line marker", Src: "a # x\nb\n", Want: []int{1}},
		{Name: "block still works", Src: "/* x */\n", Want: []int{1}},
		{Name: "slashes are not the marker", Src: "a // b\n"},
	})
}
