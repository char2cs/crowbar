package seed

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

func Seed(
	ctx context.Context,
	home string,
	installer Installer,
	enroller Enroller,
	pkg []byte,
) error {
	if len(pkg) == 0 {
		return nil
	}
	unpacked, err := installStaged(ctx, home, installer, pkg)
	if err != nil {
		return fmt.Errorf("bundled: install: %w", err)
	}
	if err = enroller.Enroll(ctx, unpacked); err != nil {
		return fmt.Errorf("bundled: enroll %s: %w", unpacked.ID, err)
	}
	return nil
}

func installStaged(
	ctx context.Context,
	home string,
	installer Installer,
	pkg []byte,
) (
	unpacked unpack.Result,
	err error,
) {
	path, err := stage(home, pkg)
	if err != nil {
		return unpack.Result{}, err
	}
	unpacked, err = installer.Install(ctx, path)
	return unpacked, errors.Join(err, os.Remove(path))
}

func stage(
	home string,
	pkg []byte,
) (
	path string,
	err error,
) {
	dir := filepath.Join(home, layout.IncomingDir)
	if err = os.MkdirAll(dir, layout.DirMode); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, layout.TempPattern)
	if err != nil {
		return "", err
	}
	if err = layout.FillAndSync(file, pkg); err != nil {
		return "", errors.Join(err, os.Remove(file.Name()))
	}
	return file.Name(), nil
}
