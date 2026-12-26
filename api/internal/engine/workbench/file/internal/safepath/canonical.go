package safepath

import (
	"path/filepath"
	"strings"
)

func Canonical(
	path string,
) (canonical string) {
	clean := filepath.Clean(path)
	ancestor := existingAncestor(clean)
	if ancestor == "" {
		return clean
	}
	canon, found := evalSymlinks(ancestor)
	if !found {
		return clean
	}
	return filepath.Join(canon, strings.TrimPrefix(clean, ancestor))
}
