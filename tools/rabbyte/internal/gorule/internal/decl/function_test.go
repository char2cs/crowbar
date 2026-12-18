package decl_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

const functionSource = `package p

func plain() {}

func named() (x int) {
	g := func() {
		return
	}
	g()
	return 1
}

func unnamed() (int, error) {
	return 0, nil
}

func params(a, b int, c string) {}

func declared() int
`

func functionNamed(
	t *testing.T,
	index int,
) decl.Function {
	t.Helper()
	file := ruletest.ParseSource(t, "a.go", functionSource)
	return decl.Functions(file.AST)[index]
}

func TestFunctionsIncludesLiterals(t *testing.T) {
	file := ruletest.ParseSource(t, "a.go", functionSource)
	ruletest.AssertCount(t, len(decl.Functions(file.AST)), 6)
}

func resultKind(function decl.Function) string {
	if function.HasNamedResults() {
		return "named"
	}
	if function.HasUnnamedResults() {
		return "unnamed"
	}
	return "none"
}

func assertResultKind(
	t *testing.T,
	function decl.Function,
	want string,
) {
	t.Helper()
	got := resultKind(function)
	if got != want {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestFunctionResults(t *testing.T) {
	tests := []struct {
		name  string
		index int
		want  string
	}{
		{name: "no results", index: 0, want: "none"},
		{name: "named results", index: 1, want: "named"},
		{name: "unnamed results", index: 2, want: "unnamed"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertResultKind(t, functionNamed(t, test.index), test.want)
		})
	}
}

func TestOwnReturnsSkipsNestedLiterals(t *testing.T) {
	ruletest.AssertCount(t, len(functionNamed(t, 1).OwnReturns()), 1)
}

func TestOwnReturnsWithoutBody(t *testing.T) {
	ruletest.AssertCount(t, len(functionNamed(t, 4).OwnReturns()), 0)
}

func TestParamTypesExpandsGroupedNames(t *testing.T) {
	ruletest.AssertCount(t, len(decl.ParamTypes(functionNamed(t, 3).Type.Params)), 3)
}

func TestParamTypesNilList(t *testing.T) {
	ruletest.AssertCount(t, len(decl.ParamTypes(nil)), 0)
}
