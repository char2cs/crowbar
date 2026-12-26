package decl_test

import (
	"go/ast"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

const declarationsSource = `package p

type A struct{}
type b struct{}

var X, y = 1, 2

const Z = 3

func F() {}
func g() {}
func (a A) M() {}
`

func identNames(idents []*ast.Ident) (names []string) {
	for _, ident := range idents {
		names = append(names, ident.Name)
	}
	return names
}

func TestDeclarationCounts(t *testing.T) {
	file := ruletest.ParseSource(t, "a.go", declarationsSource)
	tests := []struct {
		name string
		got  int
		want int
	}{
		{name: "types", got: len(decl.TypeSpecs(file.AST)), want: 2},
		{name: "vars", got: len(decl.VarSpecs(file.AST)), want: 1},
		{name: "consts", got: len(decl.ConstSpecs(file.AST)), want: 1},
		{name: "funcs", got: len(decl.FuncDecls(file.AST)), want: 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ruletest.AssertCount(t, test.got, test.want)
		})
	}
}

func TestExportedNames(t *testing.T) {
	file := ruletest.ParseSource(t, "a.go", declarationsSource)
	got := identNames(decl.ExportedNames(file.AST))
	slices.Sort(got)
	want := []string{"A", "F", "X", "Z"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func assertTypeName(
	t *testing.T,
	expr string,
	want string,
) {
	t.Helper()
	file := ruletest.ParseSource(t, "a.go", "package p\n\nvar _ "+expr+"\n")
	got := decl.TypeName(decl.VarSpecs(file.AST)[0].Type)
	if got != want {
		t.Errorf("TypeName(%s) = %q want %q", expr, got, want)
	}
}

func TestTypeName(t *testing.T) {
	tests := []struct {
		expr string
		want string
	}{
		{expr: "Thing", want: "Thing"},
		{expr: "*Thing", want: "Thing"},
		{expr: "[]Thing", want: ""},
		{expr: "pkg.Thing", want: ""},
	}
	for _, test := range tests {
		t.Run(test.expr, func(t *testing.T) {
			assertTypeName(t, test.expr, test.want)
		})
	}
}
