package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func CopyLimited(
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
		err = Rejectf(PackageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	if err == nil {
		err = dst.Sync()
	}
	return errors.Join(err, dst.Close())
}

func RequireSize(
	path string,
) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > model.MaxPackageBytes {
		return Rejectf(PackageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	return nil
}

func ReadPackage(
	path string,
) (
	raw []byte,
	digest string,
	err error,
) {
	if err = RequireSize(path); err != nil {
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
		return nil, "", Rejectf(PackageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}
