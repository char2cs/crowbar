package bundle

import (
	"errors"
	"os"
	"path/filepath"
)

func writeAtomic(
	path string,
	data []byte,
) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return err
	}
	if err := fillAndSync(tmp, data); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return syncDir(dir)
}

func fillAndSync(
	file *os.File,
	data []byte,
) error {
	if _, err := file.Write(data); err != nil {
		return errors.Join(err, file.Close())
	}
	if err := file.Sync(); err != nil {
		return errors.Join(err, file.Close())
	}
	return file.Close()
}

func syncDir(
	dir string,
) error {
	handle, err := os.Open(filepath.Clean(dir))
	if err != nil {
		return err
	}
	return errors.Join(handle.Sync(), handle.Close())
}
