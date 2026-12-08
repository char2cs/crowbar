package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const reasonOverLimit = "larger than %d bytes"

func (u *Unpacker) Receive(
	src string,
) (
	incoming string,
	err error,
) {
	if err = requireSize(src); err != nil {
		return "", err
	}
	dir := filepath.Join(u.home, incomingDir)
	if err = os.MkdirAll(dir, dirMode); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return "", err
	}
	if err = copyLimited(tmp, src); err != nil {
		return "", errors.Join(err, os.Remove(tmp.Name()))
	}
	incoming = filepath.Join(dir, filepath.Base(src))
	if err = os.Rename(tmp.Name(), incoming); err != nil {
		return "", errors.Join(err, os.Remove(tmp.Name()))
	}
	return incoming, syncDir(dir)
}

func copyLimited(
	dst *os.File,
	src string,
) error {
	source, err := os.Open(filepath.Clean(src))
	if err != nil {
		return errors.Join(err, dst.Close())
	}
	written, err := io.Copy(dst, io.LimitReader(source, model.MaxPackageBytes+1))
	err = errors.Join(err, source.Close())
	if err == nil && written > model.MaxPackageBytes {
		err = rejectf(packageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	if err == nil {
		err = dst.Sync()
	}
	return errors.Join(err, dst.Close())
}

func requireSize(
	path string,
) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > model.MaxPackageBytes {
		return rejectf(packageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	return nil
}

func readPackage(
	path string,
) (
	raw []byte,
	digest string,
	err error,
) {
	if err = requireSize(path); err != nil {
		return nil, "", err
	}
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, "", err
	}
	raw, err = io.ReadAll(io.LimitReader(file, model.MaxPackageBytes+1))
	if err = errors.Join(err, file.Close()); err != nil {
		return nil, "", err
	}
	if len(raw) > model.MaxPackageBytes {
		return nil, "", rejectf(packageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}
