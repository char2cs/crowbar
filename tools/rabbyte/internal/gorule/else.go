package gorule

import (
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	elseRule    = 3
	elseMessage = "no else; use a guard clause"
)

func Else(file *source.File) (findings []finding.Finding) {
	for _, branch := range Collect[*ast.IfStmt](file.AST) {
		if branch.Else != nil {
			findings = append(findings, file.Finding(branch.Else.Pos(), elseRule, elseMessage))
		}
	}
	return findings
}
