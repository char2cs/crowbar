package decl_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
)

func TestImportNameAndPath(t *testing.T) {
	tests := []struct {
		name     string
		spec     string
		wantName string
		wantPath string
	}{
		{name: "plain", spec: `"net/url"`, wantName: "url", wantPath: "net/url"},
		{name: "aliased", spec: `str "strings"`, wantName: "str", wantPath: "strings"},
		{name: "versioned", spec: `"github.com/x/jsonschema/v6"`, wantName: "jsonschema", wantPath: "github.com/x/jsonschema/v6"},
		{name: "go prefix", spec: `"github.com/zalando/go-keyring"`, wantName: "keyring", wantPath: "github.com/zalando/go-keyring"},
		{name: "hyphen", spec: `"github.com/x/some-lib"`, wantName: "somelib", wantPath: "github.com/x/some-lib"},
		{name: "blank", spec: `_ "embed"`, wantName: "_", wantPath: "embed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertImport(t, parseImport(t, tt.spec), tt.wantName, tt.wantPath)
		})
	}
}

func assertImport(
	t *testing.T,
	spec *ast.ImportSpec,
	wantName string,
	wantPath string,
) {
	t.Helper()
	if got := decl.ImportName(spec); got != wantName {
		t.Errorf("name = %q want %q", got, wantName)
	}
	if got := decl.ImportPath(spec); got != wantPath {
		t.Errorf("path = %q want %q", got, wantPath)
	}
}

func parseImport(
	t *testing.T,
	spec string,
) *ast.ImportSpec {
	t.Helper()
	tree, err := parser.ParseFile(token.NewFileSet(), "a.go", "package p\n\nimport "+spec+"\n", parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	return tree.Imports[0]
}
