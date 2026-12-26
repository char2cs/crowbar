package matcher

import (
	"io/fs"

	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

type skipper struct {
	matcher ignore.Matcher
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
