package layout

import (
	"fmt"
	"go/ast"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	typeFileRule     = 8
	extraTypeMessage = "one type per file; move %s to its own file"
	typeNameMessage  = "file must be named %s.go after its type %s"
	knownOS          = "aix android darwin dragonfly freebsd hurd illumos ios js linux nacl netbsd openbsd plan9 solaris wasip1 windows zos"
	knownArch        = "386 amd64 amd64p32 arm armbe arm64 arm64be loong64 mips mipsle mips64 mips64le mips64p32 mips64p32le ppc ppc64 ppc64le riscv riscv64 s390 s390x sparc sparc64 wasm"
)

func typeFileCheck(file *source.File) []finding.Finding {
	if file.IsTest() {
		return nil
	}
	specs := decl.TypeSpecs(file.AST)
	if len(specs) == 0 {
		return nil
	}
	if len(specs) > 1 {
		return extraTypes(file, specs[1:])
	}
	expected := snake(specs[0].Name.Name)
	if trimBuildSuffix(file.Stem()) == expected {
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

func trimBuildSuffix(stem string) string {
	trimmed := trimSuffixOf(stem, knownArch)
	if trimmed != stem {
		return trimSuffixOf(trimmed, knownOS)
	}
	return trimSuffixOf(stem, knownOS)
}

func trimSuffixOf(
	stem string,
	names string,
) string {
	for _, name := range strings.Fields(names) {
		if trimmed, found := strings.CutSuffix(stem, "_"+name); found && trimmed != "" {
			return trimmed
		}
	}
	return stem
}
