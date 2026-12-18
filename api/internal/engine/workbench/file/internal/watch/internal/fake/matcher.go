package fake

import (
	"path/filepath"
	"slices"
	"strings"
)

type NamedMatcher struct {
	Names []string
}

func (m NamedMatcher) MatchFile(
	absPath string,
) bool {
	return m.matches(absPath)
}

func (m NamedMatcher) MatchDir(
	absPath string,
) bool {
	return m.matches(absPath)
}

func (m NamedMatcher) matches(
	absPath string,
) bool {
	segments := strings.Split(filepath.ToSlash(absPath), "/")
	return slices.ContainsFunc(segments, m.hasName)
}

func (m NamedMatcher) hasName(
	segment string,
) bool {
	return slices.Contains(m.Names, segment)
}
