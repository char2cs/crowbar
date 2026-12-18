package fs

import (
	"fmt"
	"os"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func (files *Files) Remove(
	scope brokermodel.Scope,
	path string,
	depth brokermodel.Depth,
) (
	err error,
) {
	return files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		if rel == "." {
			return rejection.ErrRootItself
		}
		return removeAt(root, rel, depth)
	})
}

func removeAt(
	root *os.Root,
	rel string,
	depth brokermodel.Depth,
) (
	err error,
) {
	switch depth {
	case brokermodel.DepthSingle:
		err = root.Remove(rel)
	case brokermodel.DepthTree:
		err = root.RemoveAll(rel)
	default:
		return rejection.ErrInvalidDepth
	}
	if err != nil {
		return fmt.Errorf("fs: remove: %w", err)
	}
	return nil
}
