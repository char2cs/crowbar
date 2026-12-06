package gorule

import (
	"fmt"
	"go/ast"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	typeFileRule     = 8
	extraTypeMessage = "one type per file; move %s to its own file"
	typeNameMessage  = "file must be named %s.go after its type %s"
)

func TypeFile(file *source.File) []finding.Finding {
	if file.IsTest() {
		return nil
	}
	specs := TypeSpecs(file.AST)
	if len(specs) == 0 {
		return nil
	}
	if len(specs) > 1 {
		return extraTypes(file, specs[1:])
	}
	expected := Snake(specs[0].Name.Name)
	if file.Stem() == expected {
		return nil
	}
	message := fmt.Sprintf(typeNameMessage, expected, specs[0].Name.Name)
	return []finding.Finding{file.Finding(specs[0].Pos(), typeFileRule, message)}
}

func extraTypes(
	file *source.File,
	extras []*ast.TypeSpec,
) (findings []finding.Finding) {
	for _, extra := range extras {
		message := fmt.Sprintf(extraTypeMessage, extra.Name.Name)
		findings = append(findings, file.Finding(extra.Pos(), typeFileRule, message))
	}
	return findings
}
