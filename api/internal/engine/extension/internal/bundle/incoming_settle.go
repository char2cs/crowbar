package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const reasonNotIncoming = "path %q is not a file queued in the incoming directory"

func (i *Incoming) Discard(
	path string,
) error {
	if err := i.require(path); err != nil {
		return err
	}
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (i *Incoming) Quarantine(
	path string,
) error {
	if err := i.require(path); err != nil {
		return err
	}
	failed := filepath.Join(i.dir, failedDir)
	if err := os.MkdirAll(failed, dirMode); err != nil {
		return err
	}
	if err := os.Rename(path, filepath.Join(failed, filepath.Base(path))); err != nil {
		return err
	}
	return errors.Join(syncDir(failed), syncDir(i.dir))
}

func (i *Incoming) require(
	path string,
) error {
	if filepath.Dir(filepath.Clean(path)) == i.dir {
		return nil
	}
	return fault.Invalid{Reason: fmt.Sprintf(reasonNotIncoming, path)}
}
