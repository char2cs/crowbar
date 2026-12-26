package flow

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	conditionRule    = 5
	maxOperands      = 2
	conditionMessage = "condition has %d operands; extract a named boolean"
)

func conditionCheck(file *source.File) (findings []finding.Finding) {
	for _, branch := range decl.Collect[*ast.IfStmt](file.AST) {
		findings = append(findings, conditionFindings(file, branch.Cond)...)
	}
	for _, loop := range decl.Collect[*ast.ForStmt](file.AST) {
		findings = append(findings, conditionFindings(file, loop.Cond)...)
	}
	return findings
}

func conditionFindings(
	file *source.File,
	condition ast.Expr,
) []finding.Finding {
	if condition == nil || operandCount(condition) <= maxOperands {
		return nil
	}
	message := fmt.Sprintf(conditionMessage, operandCount(condition))
	return []finding.Finding{file.Finding(condition.Pos(), conditionRule, message)}
}

func operandCount(expr ast.Expr) int {
	binary, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok || !isLogical(binary.Op) {
		return 1
	}
	return operandCount(binary.X) + operandCount(binary.Y)
}

func isLogical(operator token.Token) bool {
	return operator == token.LAND || operator == token.LOR
}
