package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

const reasonFolder = "%s is a folder, not a package file"

func CopyLimited(
	dst *os.File,
	src string,
) error {
	source, err := os.Open(filepath.Clean(src))
	if err != nil {
		return errors.Join(err, dst.Close())
	}
	written, err := io.Copy(dst, io.LimitReader(source, quota.MaxPackageBytes+1))
	err = errors.Join(err, source.Close())
	if err == nil && written > quota.MaxPackageBytes {
		err = Rejectf(PackageKey, reasonOverLimit, quota.MaxPackageBytes)
	}
	if err == nil {
		err = dst.Sync()
	}
	return Unwritten(errors.Join(err, dst.Close()))
}

func RequireSize(
	path string,
) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return Rejectf(PackageKey, reasonFolder, path)
	}
	if info.Size() > quota.MaxPackageBytes {
		return Rejectf(PackageKey, reasonOverLimit, quota.MaxPackageBytes)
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
	raw, err = io.ReadAll(io.LimitReader(file, quota.MaxPackageBytes+1))
	if err = errors.Join(err, file.Close()); err != nil {
		return nil, "", err
	}
	if len(raw) > quota.MaxPackageBytes {
		return nil, "", Rejectf(PackageKey, reasonOverLimit, quota.MaxPackageBytes)
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}
