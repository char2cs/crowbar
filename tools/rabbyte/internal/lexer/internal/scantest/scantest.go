package scantest

import (
	"slices"
	"testing"
)

func Run(
	t *testing.T,
	scan func(src []byte) []int,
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
	scan func(src []byte) []int,
	test Case,
) {
	t.Helper()
	got := scan([]byte(test.Src))
	if !slices.Equal(got, test.Want) {
		t.Errorf("comment lines = %v, want %v\nsource:\n%s", got, test.Want, test.Src)
	}
}
