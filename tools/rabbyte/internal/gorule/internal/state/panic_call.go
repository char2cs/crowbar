package state

import (
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	panicRule    = 27
	panicName    = "panic"
	panicMessage = "no panic outside package main; return an error"
)

func panicCallCheck(file *source.File) (findings []finding.Finding) {
	if file.AST.Name.Name == decl.MainPackage {
		return nil
	}
	for _, call := range decl.Collect[*ast.CallExpr](file.AST) {
		ident, ok := call.Fun.(*ast.Ident)
		if ok && ident.Name == panicName {
			findings = append(findings, file.Finding(call.Pos(), panicRule, panicMessage))
		}
	}
	return findings
}
