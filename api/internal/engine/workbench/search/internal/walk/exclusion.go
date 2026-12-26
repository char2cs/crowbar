package walk

import (
	"io/fs"
	"slices"
)

type exclusion struct {
	names []string
	next  Skipper
}

func Exclude(
	names []string,
	next Skipper,
) Skipper {
	return exclusion{names: names, next: next}
}

func (e exclusion) Skip(
	absPath string,
	entry fs.DirEntry,
) bool {
	return slices.Contains(e.names, entry.Name()) || e.next.Skip(absPath, entry)
}
