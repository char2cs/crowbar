package gorule

import (
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	panicRule    = 27
	panicName    = "panic"
	panicMessage = "no panic outside package main; return an error"
)

func PanicCall(file *source.File) (findings []finding.Finding) {
	if file.AST.Name.Name == mainPackage {
		return nil
	}
	for _, call := range Collect[*ast.CallExpr](file.AST) {
		ident, ok := call.Fun.(*ast.Ident)
		if ok && ident.Name == panicName {
			findings = append(findings, file.Finding(call.Pos(), panicRule, panicMessage))
		}
	}
	return findings
}
