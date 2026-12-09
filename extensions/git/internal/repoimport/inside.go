package repoimport

import (
	"path/filepath"
	"strings"
)

const parentPrefix = ".."

func inside(
	root string,
	path string,
) bool {
	relative, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	if err != nil {
		return false
	}
	return relative != parentPrefix && !strings.HasPrefix(relative, parentPrefix+string(filepath.Separator))
}
