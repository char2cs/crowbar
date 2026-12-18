package scantest_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"
)

func TestRun(t *testing.T) {
	first := func(src []byte) []int {
		return []int{len(src)}
	}
	scantest.Run(t, first, []scantest.Case{
		{Name: "reports source length", Src: "abc", Want: []int{3}},
		{Name: "empty source", Src: "", Want: []int{0}},
	})
}
