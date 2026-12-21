package folderrule

import "path/filepath"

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
	if IsSource(slashed) {
		return sourceFile
	}
	if isSource(slashed) && isTest(slashed) && !isVendored(slashed) {
		return testFile
	}
	return otherFile
}
