package lexer_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
)

type Case struct {
	Name string
	Src  string
	Want []int
}

func Run(
	t *testing.T,
	scan lexer.Scanner,
	cases []Case,
) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			assertLines(t, scan, test)
		})
	}
}

func assertLines(
	t *testing.T,
	scan lexer.Scanner,
	test Case,
) {
	t.Helper()
	got := scan([]byte(test.Src))
	if !slices.Equal(got, test.Want) {
		t.Errorf("comment lines = %v, want %v\nsource:\n%s", got, test.Want, test.Src)
	}
}
