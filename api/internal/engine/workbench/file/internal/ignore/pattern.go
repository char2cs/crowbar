package ignore

import (
	"path"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

const (
	patternComment    = "#"
	patternNegate     = "!"
	patternEscapeHash = `\#`
	patternEscapeBang = `\!`
	patternSlash      = "/"
	patternTrimSet    = " \t\r"
)

type ignorePattern struct {
	glob     string
	anchored bool
	negate   bool
	dirOnly  bool
}

func parseIgnorePattern(
	line string,
) (
	pattern ignorePattern,
	ok bool,
) {
	line = strings.TrimRight(line, patternTrimSet)
	if line == "" || strings.HasPrefix(line, patternComment) {
		return ignorePattern{}, false
	}

	negate := strings.HasPrefix(line, patternNegate)
	escaped := strings.HasPrefix(line, patternEscapeHash) || strings.HasPrefix(line, patternEscapeBang)
	if negate || escaped {
		line = line[1:]
	}

	trimmed := strings.TrimSuffix(line, patternSlash)
	glob := strings.TrimPrefix(trimmed, patternSlash)
	if glob == "" || !doublestar.ValidatePattern(glob) {
		return ignorePattern{}, false
	}
	return ignorePattern{
		glob:     glob,
		anchored: strings.Contains(trimmed, patternSlash),
		negate:   negate,
		dirOnly:  trimmed != line,
	}, true
}

func (p ignorePattern) matches(
	rel string,
	kind ignoreEntryKind,
) bool {
	if p.dirOnly && kind != ignoreKindDir {
		return false
	}
	if p.anchored {
		return doublestar.MatchUnvalidated(p.glob, rel)
	}
	return doublestar.MatchUnvalidated(p.glob, path.Base(rel))
}
