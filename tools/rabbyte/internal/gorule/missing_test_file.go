package gorule

import (
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	missingTestRule    = 42
	testStemSuffix     = "_test"
	missingTestMessage = "%s.go needs %s_test.go beside it"
)

func MissingTest(pkg *source.Package) (findings []finding.Finding) {
	stems := pkg.Stems()
	for _, file := range pkg.Files {
		if needsTest(file) && !stems[file.Stem()+testStemSuffix] {
			message := fmt.Sprintf(missingTestMessage, file.Stem(), file.Stem())
			findings = append(findings, file.Finding(file.AST.Name.Pos(), missingTestRule, message))
		}
	}
	return findings
}

func needsTest(file *source.File) bool {
	return !file.IsTest() && file.Stem() != mainPackage && len(FuncDecls(file.AST)) > 0
}
