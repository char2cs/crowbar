package incoming

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const failedDir = "failed"

type spool struct {
	dir string
}

func newSpool(
	home string,
) *spool {
	return &spool{dir: filepath.Join(home, layout.IncomingDir)}
}

func (i *spool) Files() (
	paths []string,
	err error,
) {
	entries, err := os.ReadDir(i.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && !strings.HasPrefix(entry.Name(), layout.TempPrefix) {
			paths = append(paths, filepath.Join(i.dir, entry.Name()))
		}
	}
	return paths, nil
}

func (i *spool) Folder() (
	dir string,
	err error,
) {
	if err = os.MkdirAll(i.dir, layout.DirMode); err != nil {
		return "", err
	}
	return i.dir, nil
}

func (i *spool) Sweep() error {
	entries, err := os.ReadDir(i.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), layout.TempPrefix) {
			failures = append(failures, os.Remove(filepath.Join(i.dir, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func (i *spool) Request(
	request UninstallRequest,
) error {
	raw, err := json.Marshal(request)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(i.dir, layout.DirMode); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(i.dir, layout.TempPattern)
	if err != nil {
		return err
	}
	if err = writeSynced(tmp, raw); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	target := filepath.Join(i.dir, requestPrefix+request.ID+requestSuffix)
	if err = os.Rename(tmp.Name(), target); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return layout.SyncDir(i.dir)
}

func writeSynced(
	file *os.File,
	raw []byte,
) error {
	_, err := file.Write(raw)
	if err == nil {
		err = file.Sync()
	}
	return errors.Join(err, file.Close())
}

const reasonNotIncoming = "path %q is not a file queued in the incoming directory"

func (i *spool) Discard(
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

func (i *spool) Quarantine(
	path string,
) error {
	if err := i.require(path); err != nil {
		return err
	}
	failed := filepath.Join(i.dir, failedDir)
	if err := os.MkdirAll(failed, layout.DirMode); err != nil {
		return err
	}
	if err := os.Rename(path, filepath.Join(failed, filepath.Base(path))); err != nil {
		return err
	}
	return errors.Join(layout.SyncDir(failed), layout.SyncDir(i.dir))
}

func (i *spool) require(
	path string,
) error {
	if filepath.Dir(filepath.Clean(path)) == i.dir {
		return nil
	}
	return fault.Invalid{Reason: fmt.Sprintf(reasonNotIncoming, path)}
}

func New(
	home string,
) Incoming {
	held := newSpool(home)
	return held
}
