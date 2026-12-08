package bundle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	bundledID       = domain.ExtensionID("git")
	reasonBundledID = "the bundled package must have id %s, not %s"
)

func Seed(
	ctx context.Context,
	home string,
	installer bundledInstaller,
	enroller bundledEnroller,
	pkg []byte,
) error {
	if len(pkg) == 0 {
		return nil
	}
	unpacked, err := installStaged(ctx, home, installer, pkg)
	if err != nil {
		return fmt.Errorf("bundled: install: %w", err)
	}
	if unpacked.ID != bundledID {
		return model.Invalid{Reason: fmt.Sprintf(reasonBundledID, bundledID, unpacked.ID)}
	}
	if err = enroller.Enroll(ctx, unpacked); err != nil {
		return fmt.Errorf("bundled: enroll %s: %w", unpacked.ID, err)
	}
	return nil
}

func installStaged(
	ctx context.Context,
	home string,
	installer bundledInstaller,
	pkg []byte,
) (
	unpacked Unpacked,
	err error,
) {
	path, err := stage(home, pkg)
	if err != nil {
		return Unpacked{}, err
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
	dir := filepath.Join(home, incomingDir)
	if err = os.MkdirAll(dir, dirMode); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return "", err
	}
	if err = fillAndSync(file, pkg); err != nil {
		return "", errors.Join(err, os.Remove(file.Name()))
	}
	return file.Name(), nil
}
