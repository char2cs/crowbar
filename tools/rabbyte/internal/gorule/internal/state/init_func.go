package state

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	initFuncRule    = 24
	initName        = "init"
	initFuncMessage = "no init(); wire dependencies explicitly"
)

func initFuncCheck(file *source.File) (findings []finding.Finding) {
	for _, function := range decl.FuncDecls(file.AST) {
		if function.Recv == nil && function.Name.Name == initName {
			findings = append(findings, file.Finding(function.Pos(), initFuncRule, initFuncMessage))
		}
	}
	return findings
}
