package folderrule

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	testsDir      = "__tests__"
	testsTree     = "tests"
	swiftTestsDir = "Tests"
)

func isTest(path string) bool {
	return hasTestSuffix(path) || isInTestDir(path)
}

func hasTestSuffix(path string) bool {
	return slices.ContainsFunc(testSuffixes(), func(suffix string) bool {
		return strings.HasSuffix(path, suffix)
	})
}

func isInTestDir(path string) bool {
	dirs := strings.Split(filepath.Dir(path), "/")
	return slices.Contains(dirs, testsDir) || slices.Contains(dirs, languageTestDir(filepath.Ext(path))) || isGoTestsTree(path)
}

func isGoTestsTree(path string) bool {
	return filepath.Ext(path) == ".go" && source.UnderTestsRoot(path)
}

func languageTestDir(extension string) string {
	switch extension {
	case ".rs":
		return testsTree
	case ".swift":
		return swiftTestsDir
	}
	return testsDir
}

func testSuffixes() []string {
	return []string{"_test.go", ".test.ts", ".test.tsx"}
}
