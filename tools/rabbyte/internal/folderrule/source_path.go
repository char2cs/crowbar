package folderrule

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
)

type fileKind int

const (
	otherFile fileKind = iota
	sourceFile
	testFile
)

func kindIn(
	root string,
	path string,
) fileKind {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return otherFile
	}
	slashed := filepath.ToSlash(relative)
	switch {
	case IsSource(slashed):
		return sourceFile
	case isSource(slashed) && isTest(slashed) && !isVendored(slashed):
		return testFile
	}
	return otherFile
}

func IsSource(path string) bool {
	return isSource(path) && !isTest(path) && !isVendored(path)
}

func isSource(path string) bool {
	return slices.Contains(sourceSuffixes(), filepath.Ext(path))
}

func isVendored(path string) bool {
	return slices.ContainsFunc(treerule.Vendored(), func(vendored string) bool {
		return strings.Contains("/"+path, "/"+vendored+"/")
	})
}

func sourceSuffixes() []string {
	return []string{".go", ".ts", ".tsx", ".rs", ".swift"}
}
