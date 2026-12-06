package gorule

import (
	"fmt"
	"go/ast"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	statelessTypeRule    = 11
	statelessTypeMessage = "%s has no fields; make its methods package-level functions"
)

func StatelessType(pkg *source.Package) (findings []finding.Finding) {
	withMethods := receiverNames(pkg)
	for _, file := range pkg.Files {
		findings = append(findings, statelessTypes(file, withMethods)...)
	}
	return findings
}

func receiverNames(pkg *source.Package) (names []string) {
	for _, file := range pkg.Files {
		names = append(names, receiversIn(file)...)
	}
	return names
}

func receiversIn(file *source.File) (names []string) {
	for _, function := range FuncDecls(file.AST) {
		if function.Recv != nil && len(function.Recv.List) > 0 {
			names = append(names, receiverTypeName(function.Recv.List[0].Type))
		}
	}
	return names
}

func receiverTypeName(expr ast.Expr) string {
	if generic, ok := expr.(*ast.IndexExpr); ok {
		return TypeName(generic.X)
	}
	return TypeName(expr)
}

func statelessTypes(
	file *source.File,
	withMethods []string,
) (findings []finding.Finding) {
	if file.IsTest() {
		return nil
	}
	for _, spec := range TypeSpecs(file.AST) {
		if isEmptyStruct(spec.Type) && slices.Contains(withMethods, spec.Name.Name) {
			message := fmt.Sprintf(statelessTypeMessage, spec.Name.Name)
			findings = append(findings, file.Finding(spec.Pos(), statelessTypeRule, message))
		}
	}
	return findings
}
