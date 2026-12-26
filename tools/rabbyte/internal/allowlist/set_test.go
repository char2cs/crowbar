package allowlist_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/allowlist"
)

type allowsCase struct {
	name       string
	text       string
	file       string
	identifier string
	want       bool
}

func assertAllows(
	t *testing.T,
	test allowsCase,
) {
	t.Helper()
	set, err := allowlist.Parse(test.text)
	if err != nil {
		t.Fatal(err)
	}
	if got := set.Allows(test.file, test.identifier); got != test.want {
		t.Errorf("Allows = %v want %v", got, test.want)
	}
}

func TestAllows(t *testing.T) {
	tests := []allowsCase{
		{name: "empty list allows nothing", text: "", file: "a.go", identifier: "Branch"},
		{name: "listed pair", text: "a.go Branch\n", file: "a.go", identifier: "Branch", want: true},
		{name: "blank lines and spacing", text: "\n  a/b.go   Branch  \n\n", file: "a/b.go", identifier: "Branch", want: true},
		{name: "other identifier", text: "a.go Branch\n", file: "a.go", identifier: "Worktree"},
		{name: "other file", text: "a.go Branch\n", file: "b.go", identifier: "Branch"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertAllows(t, test)
		})
	}
}
