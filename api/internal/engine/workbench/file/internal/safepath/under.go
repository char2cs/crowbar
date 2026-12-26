package safepath

import (
	"path/filepath"
	"strings"
)

func Under(
	path string,
	root string,
) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(filepath.Separator))
}
