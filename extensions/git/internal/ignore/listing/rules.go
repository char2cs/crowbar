package listing

import (
	"path"
	"strings"
)

const (
	RulesFile = ".gitignore"
	folderEnd = "/"
)

func MayHoldRules(entry string) bool {
	return strings.HasSuffix(entry, folderEnd) || path.Base(entry) == RulesFile
}
