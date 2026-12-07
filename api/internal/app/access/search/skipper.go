package search

import "io/fs"

type skipper struct {
	matcher Matcher
}

func (s skipper) Skip(
	absPath string,
	entry fs.DirEntry,
) bool {
	if entry.IsDir() {
		return s.matcher.MatchDir(absPath)
	}
	return s.matcher.MatchFile(absPath)
}
