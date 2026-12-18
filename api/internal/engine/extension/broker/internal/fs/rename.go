package fs

import (
	"fmt"
	"os"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func (files *Files) Rename(
	scope brokermodel.Scope,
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
		return rejection.ErrCrossRoot
	}
	return files.open(source, func(root *os.Root) error {
		if renameErr := root.Rename(source.rel, destination.rel); renameErr != nil {
			return fmt.Errorf("fs: rename: %w", renameErr)
		}
		return nil
	})
}
