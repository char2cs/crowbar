package search

import (
	"io/fs"
	"slices"
)

type exclusion struct {
	names []string
	next  Skipper
}

func (e exclusion) Skip(
	absPath string,
	entry fs.DirEntry,
) bool {
	return slices.Contains(e.names, entry.Name()) || e.next.Skip(absPath, entry)
}
