package gorule

import (
	"go/ast"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	commentRule    = 7
	commentMessage = "comments are not allowed; refactor until the code explains itself"
)

func Comment(file *source.File) (findings []finding.Finding) {
	for _, group := range file.AST.Comments {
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
