package compilecache

import (
	"errors"
	"os"
	"path/filepath"
)

const tempPattern = ".tmp-*"

func writeAtomic(
	path string,
	data []byte,
) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), tempPattern)
	if err != nil {
		return err
	}
	if err := fillAndClose(tmp, data); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}

func fillAndClose(
	file *os.File,
	data []byte,
) error {
	_, err := file.Write(data)
	return errors.Join(err, file.Close())
}
