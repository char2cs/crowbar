package layout

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	orphanTestRule    = 43
	orphanTestMessage = "%s.go has no source file %s.go; tests live beside the code they test"
	benchStemSuffix   = "_bench"
)

func orphanTestCheck(pkg *source.Package) (findings []finding.Finding) {
	stems := pkg.Stems()
	for _, file := range pkg.Files {
		subject, ok := strings.CutSuffix(file.Stem(), testStemSuffix)
		subject = strings.TrimSuffix(subject, benchStemSuffix)
		orphaned := ok && !stems[subject]
		if orphaned && !isSharedTestHelper(subject) {
			message := fmt.Sprintf(orphanTestMessage, file.Stem(), subject)
			findings = append(findings, file.Finding(file.AST.Name.Pos(), orphanTestRule, message))
		}
	}
	return findings
}

func isSharedTestHelper(subject string) bool {
	return slices.Contains([]string{"export", "testmain"}, subject)
}
