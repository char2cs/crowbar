package watch

import (
	"context"
	"path/filepath"
	"strings"
)

type watchSpec struct {
	tree    string
	file    bool
	skip    func(dir string) bool
	anchors []string
}

type backend interface {
	events() <-chan event
	errors() <-chan error
	created(ctx context.Context, path string)
	removed(path string)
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
