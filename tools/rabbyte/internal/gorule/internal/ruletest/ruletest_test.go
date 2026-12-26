package ruletest_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func reportEveryFile(file *source.File) []finding.Finding {
	return []finding.Finding{{Path: file.Path, Line: 1, Rule: 7}}
}

func reportEveryPackage(pkg *source.Package) []finding.Finding {
	return []finding.Finding{{Path: pkg.Dir, Line: 1, Rule: 9}, {Path: pkg.Dir, Line: 2, Rule: 9}}
}

func TestBody(t *testing.T) {
	test := ruletest.Body("name", "var a = 1\n", ruletest.At(1))
	if want := []string{"a.go:3"}; !slices.Equal(test.Want, want) {
		t.Errorf("got %v want %v", test.Want, want)
	}
}

func TestRunFileCases(t *testing.T) {
	ruletest.RunFileCases(t, reportEveryFile, []ruletest.Case{
		{Name: "one finding per file", Files: map[string]string{"a.go": "package p\n"}, Want: []string{"a.go:1"}},
	})
}

func TestRunPackageCases(t *testing.T) {
	ruletest.RunPackageCases(t, reportEveryPackage, []ruletest.Case{
		{Name: "two findings", Dir: "d", Files: map[string]string{"a.go": "package p\n"}, Want: []string{"d:1", "d:2"}},
	})
}

func TestFileRuleNumbers(t *testing.T) {
	got := ruletest.FileRuleNumbers(t, []rule.FileRule{reportEveryFile}, map[string]string{"a.go": "package p\n", "b.go": "package p\n"})
	if want := []int{7}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestPackageRuleNumbers(t *testing.T) {
	got := ruletest.PackageRuleNumbers(t, []rule.PackageRule{reportEveryPackage}, map[string]string{"a.go": "package p\n"})
	if want := []int{9}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestAssertCountAndParseSource(t *testing.T) {
	file := ruletest.ParseSource(t, "a.go", "package p\n")
	ruletest.AssertCount(t, len(file.AST.Decls), 0)
}
