package checkout

import (
	"cmp"
	"path/filepath"
	"strings"
)

type Entry struct {
	Path     string
	Branch   string
	Head     string
	Prunable bool
	Locked   bool
	Bare     bool
}

func (e Entry) Ref() string {
	return cmp.Or(e.Branch, e.Head)
}

const comparedElements = 3

func (e Entry) At(path string) bool {
	return lastElements(e.Path) == lastElements(path)
}

func lastElements(path string) string {
	parts := strings.Split(filepath.ToSlash(filepath.Clean(path)), "/")
	return strings.Join(parts[max(len(parts)-comparedElements, 0):], "/")
}
