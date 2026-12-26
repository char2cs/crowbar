package signature

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	paramsRule    = 1
	paramsMessage = "parameters and results must sit one per line, with ( on the func line and ) on its own line"
	minListed     = 2
)

func paramsCheck(file *source.File) (findings []finding.Finding) {
	for _, function := range decl.Functions(file.AST) {
		findings = append(findings, signatureFindings(file, function.Type)...)
	}
	return findings
}

func signatureFindings(
	file *source.File,
	signature *ast.FuncType,
) (findings []finding.Finding) {
	if !listed(file, signatureAnchor(file, signature), signature.Params) {
		findings = append(findings, file.Finding(signature.Params.Opening, paramsRule, paramsMessage))
	}
	if signature.Results == nil {
		return findings
	}
	if !listed(file, file.Line(signature.Params.Closing), signature.Results) {
		findings = append(findings, file.Finding(signature.Results.Opening, paramsRule, paramsMessage))
	}
	return findings
}

func signatureAnchor(
	file *source.File,
	signature *ast.FuncType,
) int {
	if signature.TypeParams != nil {
		return file.Line(signature.TypeParams.Closing)
	}
	return file.Line(signature.Func)
}

func listed(
	file *source.File,
	anchorLine int,
	list *ast.FieldList,
) bool {
	starts := elementStarts(list)
	if len(starts) < minListed {
		return true
	}
	lines := []int{file.Line(list.Opening)}
	for _, start := range starts {
		lines = append(lines, file.Line(start))
	}
	opensOnAnchor := lines[0] == anchorLine
	closesAlone := file.Line(list.Closing) > file.Line(list.List[len(list.List)-1].End())
	separate := len(slices.Compact(slices.Clone(lines))) == len(lines)
	return opensOnAnchor && closesAlone && separate
}

func elementStarts(list *ast.FieldList) (starts []token.Pos) {
	for _, field := range list.List {
		starts = append(starts, fieldStarts(field)...)
	}
	return starts
}

func fieldStarts(field *ast.Field) (starts []token.Pos) {
	if len(field.Names) == 0 {
		return []token.Pos{field.Type.Pos()}
	}
	for _, name := range field.Names {
		starts = append(starts, name.Pos())
	}
	return starts
}
