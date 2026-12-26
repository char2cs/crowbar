package decl_test

import (
	"go/ast"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func assertIfCount(
	t *testing.T,
	src string,
	want int,
) {
	t.Helper()
	file := ruletest.ParseSource(t, "a.go", src)
	got := len(decl.Collect[*ast.IfStmt](file.AST))
	if got != want {
		t.Errorf("got %d ifs want %d", got, want)
	}
}

func TestCollect(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int
	}{
		{name: "none", src: "package p\n", want: 0},
		{name: "nested", src: "package p\n\nfunc f() {\n\tif a {\n\t\tif b {\n\t\t}\n\t}\n}\n", want: 2},
		{name: "else if counts as an if", src: "package p\n\nfunc f() {\n\tif a {\n\t} else if b {\n\t}\n}\n", want: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertIfCount(t, test.src, test.want)
		})
	}
}
