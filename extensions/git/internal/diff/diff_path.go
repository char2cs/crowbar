package diff

import (
	"strconv"
	"strings"
)

const (
	quote         = `"`
	quotedSplit   = ` "`
	unquotedSplit = " b/"
	sideDirLength = 2
	oldSideDir    = "a/"
	newSideDir    = "b/"
)

func diffGitPath(rest string) string {
	if strings.HasSuffix(rest, quote) {
		return trimSideDir(unquotePath(rest[strings.LastIndex(rest, quotedSplit)+1:]))
	}
	at := strings.LastIndex(rest, unquotedSplit)
	if at < 0 {
		return rest
	}
	return rest[at+len(unquotedSplit):]
}

func trimSideDir(path string) string {
	if strings.HasPrefix(path, oldSideDir) || strings.HasPrefix(path, newSideDir) {
		return path[sideDirLength:]
	}
	return path
}

func unquotePath(raw string) string {
	if !strings.HasPrefix(raw, quote) {
		return raw
	}
	unquoted, err := strconv.Unquote(raw)
	if err != nil {
		return raw
	}
	return unquoted
}
