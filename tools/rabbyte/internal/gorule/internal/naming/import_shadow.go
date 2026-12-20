package naming

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	importShadowRule    = 29
	importShadowMessage = "identifier %q shadows the imported package of the same name; rename it"
	blankName           = "_"
	dotName             = "."
	goPrefix            = "go-"
	goSuffix            = ".go"
)

func importShadowCheck(file *source.File) (findings []finding.Finding) {
	imported := importedNames(file.AST)
	if len(imported) == 0 {
		return nil
	}
	for _, ident := range localIdents(file.AST) {
		if imported[ident.Name] {
			message := fmt.Sprintf(importShadowMessage, ident.Name)
			findings = append(findings, file.Finding(ident.Pos(), importShadowRule, message))
		}
	}
	return findings
}

func importedNames(tree *ast.File) (names map[string]bool) {
	names = map[string]bool{}
	for _, spec := range tree.Imports {
		name := importName(spec)
		if isNamed(name) {
			names[name] = true
		}
	}
	return names
}

func isNamed(name string) bool {
	return name != "" && name != blankName && name != dotName
}

func importName(spec *ast.ImportSpec) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	value, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return ""
	}
	base := path.Base(withoutVersion(value))
	return strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(base, goPrefix), goSuffix), "-", "")
}

func withoutVersion(importPath string) string {
	parent, last := path.Split(strings.TrimSuffix(importPath, "/"))
	if !versionElement().MatchString(last) || parent == "" {
		return importPath
	}
	return strings.TrimSuffix(parent, "/")
}

func versionElement() *regexp.Regexp {
	return regexp.MustCompile(`^v[0-9]+$`)
}

func localIdents(tree *ast.File) (idents []*ast.Ident) {
	for _, function := range decl.Collect[*ast.FuncDecl](tree) {
		idents = append(idents, fieldIdents(function.Recv)...)
		idents = append(idents, signatureIdents(function.Type)...)
	}
	for _, literal := range decl.Collect[*ast.FuncLit](tree) {
		idents = append(idents, signatureIdents(literal.Type)...)
	}
	for _, spec := range decl.Collect[*ast.ValueSpec](tree) {
		idents = append(idents, spec.Names...)
	}
	for _, assign := range decl.Collect[*ast.AssignStmt](tree) {
		idents = append(idents, definedIdents(assign.Tok, assign.Lhs...)...)
	}
	for _, loop := range decl.Collect[*ast.RangeStmt](tree) {
		idents = append(idents, definedIdents(loop.Tok, loop.Key, loop.Value)...)
	}
	return idents
}

func signatureIdents(signature *ast.FuncType) []*ast.Ident {
	return append(fieldIdents(signature.Params), fieldIdents(signature.Results)...)
}

func fieldIdents(list *ast.FieldList) (idents []*ast.Ident) {
	if list == nil {
		return nil
	}
	for _, field := range list.List {
		idents = append(idents, field.Names...)
	}
	return idents
}

func definedIdents(
	tok token.Token,
	exprs ...ast.Expr,
) (idents []*ast.Ident) {
	if tok != token.DEFINE {
		return nil
	}
	for _, expr := range exprs {
		if ident, ok := expr.(*ast.Ident); ok {
			idents = append(idents, ident)
		}
	}
	return idents
}
