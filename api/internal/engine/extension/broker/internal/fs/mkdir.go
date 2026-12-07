package fs

import (
	"fmt"
	"os"
)

func (files *Files) Mkdir(
	scope Scope,
	path string,
) (
	err error,
) {
	return files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		if mkdirErr := root.MkdirAll(rel, defaultDir); mkdirErr != nil {
			return fmt.Errorf("fs: mkdir: %w", mkdirErr)
		}
		return nil
	})
}
