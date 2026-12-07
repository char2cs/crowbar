package fs

import (
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (files *Files) Remove(
	scope Scope,
	path string,
	depth Depth,
) (
	err error,
) {
	return files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		if rel == "." {
			return model.ErrRootItself
		}
		return removeAt(root, rel, depth)
	})
}

func removeAt(
	root *os.Root,
	rel string,
	depth Depth,
) (
	err error,
) {
	switch depth {
	case DepthSingle:
		err = root.Remove(rel)
	case DepthTree:
		err = root.RemoveAll(rel)
	default:
		return model.ErrInvalidDepth
	}
	if err != nil {
		return fmt.Errorf("fs: remove: %w", err)
	}
	return nil
}
