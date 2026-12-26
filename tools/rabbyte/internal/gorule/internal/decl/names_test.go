package decl_test

import (
	"go/ast"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

type probe struct {
	name string
	spec int
	pkg  string
	call string
}

func qualifiedAt(
	t *testing.T,
	test probe,
) bool {
	t.Helper()
	file := ruletest.ParseSource(t, "a.go", "package p\n\nvar _ = errors.New\nvar _ = f().New\nvar _ = fmt.Errorf\n")
	selector, ok := decl.VarSpecs(file.AST)[test.spec].Values[0].(*ast.SelectorExpr)
	if !ok {
		t.Fatal("not a selector")
	}
	return decl.Qualified(selector, test.pkg, test.call)
}

func requireQualified(
	t *testing.T,
	test probe,
) {
	t.Helper()
	if !qualifiedAt(t, test) {
		t.Error("want qualified")
	}
}

func requireUnqualified(
	t *testing.T,
	test probe,
) {
	t.Helper()
	if qualifiedAt(t, test) {
		t.Error("want not qualified")
	}
}

func TestQualified(t *testing.T) {
	for _, tt := range []probe{
		{name: "errors.New", spec: 0, pkg: "errors", call: "New"},
		{name: "fmt.Errorf", spec: 2, pkg: "fmt", call: "Errorf"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			requireQualified(t, tt)
		})
	}
}

func TestQualifiedRejects(t *testing.T) {
	for _, tt := range []probe{
		{name: "other package", spec: 0, pkg: "fmt", call: "New"},
		{name: "other name", spec: 2, pkg: "fmt", call: "New"},
		{name: "non identifier qualifier", spec: 1, pkg: "f", call: "New"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			requireUnqualified(t, tt)
		})
	}
}
