package fs

import (
	"fmt"
	"os"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
)

func (files *Files) Mkdir(
	scope brokermodel.Scope,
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
