package fs

import (
	"fmt"
	"os"
)

func (files *Files) Rename(
	scope Scope,
	from string,
	to string,
) (
	err error,
) {
	source, err := files.resolve(scope, from)
	if err != nil {
		return err
	}
	destination, err := files.resolve(scope, to)
	if err != nil {
		return err
	}
	if source.root != destination.root {
		return ErrCrossRoot
	}
	return files.open(source, func(root *os.Root) error {
		if renameErr := root.Rename(source.rel, destination.rel); renameErr != nil {
			return fmt.Errorf("fs: rename: %w", renameErr)
		}
		return nil
	})
}
