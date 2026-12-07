package watch

import (
	"path/filepath"
	"strings"
)

type backend interface {
	events() <-chan event
	errors() <-chan error
	close() error
}

func isUnder(
	path string,
	root string,
) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(filepath.Separator))
}
