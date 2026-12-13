package bundle

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func (i *Incoming) Request(
	request UninstallRequest,
) error {
	raw, err := json.Marshal(request)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(i.dir, dirMode); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(i.dir, tempPattern)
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
	return syncDir(i.dir)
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
