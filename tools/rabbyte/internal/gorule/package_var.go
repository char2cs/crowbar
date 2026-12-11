package gorule

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	packageVarRule    = 24
	blankName         = "_"
	problemPackage    = "problem"
	newName           = "New"
	embedDirective    = "//go:embed "
	packageVarMessage = "package-level var %s is mutable state; only errors.New, fmt.Errorf and problem.New sentinels, or Err re-exports of another package's sentinel, are allowed"
)

func PackageVar(file *source.File) (findings []finding.Finding) {
	embedded := embeddedSpecs(file.AST)
	for _, spec := range VarSpecs(file.AST) {
		if !isSentinel(file, spec) && !embedded[spec] {
			findings = append(findings, varFindings(file, spec)...)
		}
	}
	return findings
}

func varFindings(
	file *source.File,
	spec *ast.ValueSpec,
) (findings []finding.Finding) {
	for _, name := range spec.Names {
		if name.Name != blankName {
			findings = append(findings, file.Finding(name.Pos(), packageVarRule, fmt.Sprintf(packageVarMessage, name.Name)))
		}
	}
	return findings
}

func isSentinel(
	file *source.File,
	spec *ast.ValueSpec,
) bool {
	if len(spec.Values) != len(spec.Names) {
		return false
	}
	for index, value := range spec.Values {
		if !isErrorConstructor(file, value) && !isSentinelReexport(spec.Names[index], value) {
			return false
		}
	}
	return true
}

func isSentinelReexport(
	name *ast.Ident,
	expr ast.Expr,
) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	_, qualifiedByPackage := selector.X.(*ast.Ident)
	return qualifiedByPackage && strings.HasPrefix(name.Name, sentinelPrefix) && strings.HasPrefix(selector.Sel.Name, sentinelPrefix)
}

func isErrorConstructor(
	file *source.File,
	expr ast.Expr,
) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	if ident, local := call.Fun.(*ast.Ident); local {
		return file.AST.Name.Name == problemPackage && ident.Name == newName
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	standard := qualified(selector, "errors", "New") || qualified(selector, "fmt", "Errorf")
	return standard || qualified(selector, problemPackage, newName)
}

func qualified(
	selector *ast.SelectorExpr,
	packageName string,
	name string,
) bool {
	ident, ok := selector.X.(*ast.Ident)
	return ok && ident.Name == packageName && selector.Sel.Name == name
}

func embeddedSpecs(tree *ast.File) (embedded map[*ast.ValueSpec]bool) {
	embedded = map[*ast.ValueSpec]bool{}
	for _, decl := range tree.Decls {
		general, ok := decl.(*ast.GenDecl)
		if !ok || general.Tok != token.VAR {
			continue
		}
		for _, spec := range general.Specs {
			value := spec.(*ast.ValueSpec)
			soleSpec := len(general.Specs) == 1 && hasEmbedDirective(general.Doc)
			embedded[value] = len(value.Values) == 0 && (soleSpec || hasEmbedDirective(value.Doc))
		}
	}
	return embedded
}

func hasEmbedDirective(group *ast.CommentGroup) bool {
	if group == nil {
		return false
	}
	return slices.ContainsFunc(group.List, func(comment *ast.Comment) bool {
		return strings.HasPrefix(comment.Text, embedDirective)
	})
}
