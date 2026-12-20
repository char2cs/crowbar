package ruletest

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	headerLines = 2
	Header      = "package p\n\n"
	defaultFile = "a.go"
)

func Body(
	name string,
	body string,
	want ...string,
) Case {
	return Case{Name: name, Files: map[string]string{defaultFile: Header + body}, Want: want}
}

func At(line int) string {
	return fmt.Sprintf("%s:%d", defaultFile, line+headerLines)
}

func ParseSource(
	t *testing.T,
	path string,
	src string,
) *source.File {
	t.Helper()
	file, err := source.Parse(path, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func ParseFiles(
	t *testing.T,
	sources map[string]string,
) (files []*source.File) {
	t.Helper()
	for _, path := range slices.Sorted(maps.Keys(sources)) {
		src := sources[path]
		files = append(files, ParseSource(t, path, src))
	}
	return files
}

func describe(findings []finding.Finding) (lines []string) {
	for _, found := range findings {
		lines = append(lines, fmt.Sprintf("%s:%d", filepath.Base(found.Path), found.Line))
	}
	return lines
}

func assertLines(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func assertFileCase(
	t *testing.T,
	check rule.FileRule,
	test Case,
) {
	t.Helper()
	var got []string
	for _, file := range ParseFiles(t, test.Files) {
		got = append(got, describe(check(file))...)
	}
	assertLines(t, got, test.Want)
}

func assertPackageCase(
	t *testing.T,
	check rule.PackageRule,
	test Case,
) {
	t.Helper()
	dir := test.Dir
	if dir == "" {
		dir = "dir"
	}
	pkg := source.NewPackage(dir, ParseFiles(t, test.Files))
	linkPeers(t, pkg, test.Peers)
	assertLines(t, describe(check(pkg)), test.Want)
}

func linkPeers(
	t *testing.T,
	pkg *source.Package,
	peers map[string]map[string]string,
) {
	t.Helper()
	module := []*source.Package{pkg}
	for _, importPath := range slices.Sorted(maps.Keys(peers)) {
		peer := source.NewPackage(importPath, ParseFiles(t, peers[importPath]))
		peer.ImportPath = importPath
		module = append(module, peer)
	}
	source.Index(module)
}

func RunFileCases(
	t *testing.T,
	check rule.FileRule,
	cases []Case,
) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			assertFileCase(t, check, test)
		})
	}
}

func RunPackageCases(
	t *testing.T,
	check rule.PackageRule,
	cases []Case,
) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			assertPackageCase(t, check, test)
		})
	}
}

func AssertCount(
	t *testing.T,
	got int,
	want int,
) {
	t.Helper()
	if got != want {
		t.Errorf("got %d want %d", got, want)
	}
}

func FileRuleNumbers(
	t *testing.T,
	rules []rule.FileRule,
	sources map[string]string,
) (numbers []int) {
	t.Helper()
	for _, file := range ParseFiles(t, sources) {
		for _, check := range rules {
			numbers = appendRules(numbers, check(file))
		}
	}
	return numbers
}

func PackageRuleNumbers(
	t *testing.T,
	rules []rule.PackageRule,
	sources map[string]string,
) (numbers []int) {
	t.Helper()
	pkg := source.NewPackage("dir", ParseFiles(t, sources))
	for _, check := range rules {
		numbers = appendRules(numbers, check(pkg))
	}
	return numbers
}

func appendRules(
	numbers []int,
	findings []finding.Finding,
) []int {
	for _, found := range findings {
		numbers = append(numbers, found.Rule)
	}
	slices.Sort(numbers)
	return slices.Compact(numbers)
}
