package flow

import (
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	depthRule    = 2
	maxDepth     = 2
	depthMessage = "block nesting deeper than 2 levels; extract a function"
)

func depthCheck(file *source.File) (findings []finding.Finding) {
	for _, declared := range decl.FuncDecls(file.AST) {
		if declared.Body != nil {
			findings = append(findings, depthIn(file, declared.Body, 0)...)
		}
	}
	return findings
}

func depthIn(
	file *source.File,
	root ast.Node,
	level int,
) (findings []finding.Finding) {
	ast.Inspect(root, func(node ast.Node) bool {
		if transparent(root, node) || !opensLevel(node) {
			return true
		}
		findings = append(findings, depthAt(file, node, level+1)...)
		return false
	})
	return findings
}

func depthAt(
	file *source.File,
	node ast.Node,
	level int,
) []finding.Finding {
	if level > maxDepth {
		return []finding.Finding{file.Finding(node.Pos(), depthRule, depthMessage)}
	}
	return depthIn(file, node, level)
}

func transparent(
	root ast.Node,
	node ast.Node,
) bool {
	isRoot := node == nil || node == root
	return isRoot || isElseIf(root, node)
}

func isElseIf(
	root ast.Node,
	node ast.Node,
) bool {
	parent, ok := root.(*ast.IfStmt)
	return ok && parent.Else == node
}

func opensLevel(node ast.Node) bool {
	switch node.(type) {
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.FuncLit:
		return true
	}
	return false
}
