package gorule

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	cgoImportPath  = `"C"`
	commentRule    = 7
	commentMessage = "comments are not allowed; refactor until the code explains itself"
)

func Comment(file *source.File) (findings []finding.Finding) {
	preamble := cgoPreamble(file.AST)
	for _, group := range file.AST.Comments {
		if group == preamble {
			continue
		}
		findings = append(findings, groupFindings(file, group)...)
	}
	return findings
}

func groupFindings(
	file *source.File,
	group *ast.CommentGroup,
) (findings []finding.Finding) {
	for _, comment := range group.List {
		if !isDirective(comment.Text) {
			findings = append(findings, file.Finding(comment.Pos(), commentRule, commentMessage))
		}
	}
	return findings
}

func isDirective(text string) bool {
	directives := []string{"//go:build", "//go:embed", "//go:generate"}
	return slices.ContainsFunc(directives, func(directive string) bool {
		rest, found := strings.CutPrefix(text, directive)
		return found && (rest == "" || strings.HasPrefix(rest, " "))
	})
}

func cgoPreamble(file *ast.File) *ast.CommentGroup {
	for _, decl := range file.Decls {
		gen, isGen := decl.(*ast.GenDecl)
		cgoImport := isGen && gen.Tok == token.IMPORT && importsC(gen)
		if cgoImport {
			return gen.Doc
		}
	}
	return nil
}

func importsC(gen *ast.GenDecl) bool {
	return slices.ContainsFunc(gen.Specs, func(spec ast.Spec) bool {
		imported, isImport := spec.(*ast.ImportSpec)
		return isImport && imported.Path.Value == cgoImportPath
	})
}
