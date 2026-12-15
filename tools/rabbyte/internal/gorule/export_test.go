package gorule_test

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	headerLines = 2
	header      = "package p\n\n"
	defaultFile = "a.go"
)

type Case struct {
	Name  string
	Dir   string
	Files map[string]string
	Want  []string
}

func Body(
	name string,
	body string,
	want ...string,
) Case {
	return Case{Name: name, Files: map[string]string{defaultFile: header + body}, Want: want}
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

func parseFiles(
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
	rule gorule.FileRule,
	test Case,
) {
	t.Helper()
	var got []string
	for _, file := range parseFiles(t, test.Files) {
		got = append(got, describe(rule(file))...)
	}
	assertLines(t, got, test.Want)
}

func assertPackageCase(
	t *testing.T,
	rule gorule.PackageRule,
	test Case,
) {
	t.Helper()
	dir := test.Dir
	if dir == "" {
		dir = "dir"
	}
	pkg := source.NewPackage(dir, parseFiles(t, test.Files))
	assertLines(t, describe(rule(pkg)), test.Want)
}

func RunFileCases(
	t *testing.T,
	rule gorule.FileRule,
	cases []Case,
) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			assertFileCase(t, rule, test)
		})
	}
}

func RunPackageCases(
	t *testing.T,
	rule gorule.PackageRule,
	cases []Case,
) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			assertPackageCase(t, rule, test)
		})
	}
}

func assertCount(
	t *testing.T,
	got int,
	want int,
) {
	t.Helper()
	if got != want {
		t.Errorf("got %d want %d", got, want)
	}
}
