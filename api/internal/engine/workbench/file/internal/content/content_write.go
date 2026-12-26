package content

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/pathlock"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

const (
	dirPerm  os.FileMode = 0o700
	filePerm os.FileMode = 0o600
)

func Write(
	ctx context.Context,
	locks *pathlock.Table,
	repoPath string,
	filePath string,
	change model.Replacement,
) (
	string,
	error,
) {
	full, err := safepath.Resolve(repoPath, filePath)
	if err != nil {
		return "", fmt.Errorf("content: write %s: %w", filePath, err)
	}
	version, err := replace(ctx, locks, full, change)
	if err != nil {
		return "", fmt.Errorf("content: write %s: %w", filePath, err)
	}
	return version, nil
}

func WriteAbs(
	ctx context.Context,
	locks *pathlock.Table,
	abs string,
	change model.Replacement,
) (
	string,
	error,
) {
	if err := requireAbs(abs); err != nil {
		return "", fmt.Errorf("content: write %s: %w", abs, err)
	}
	version, err := replace(ctx, locks, abs, change)
	if err != nil {
		return "", fmt.Errorf("content: write %s: %w", abs, err)
	}
	return version, nil
}

func replace(
	ctx context.Context,
	locks *pathlock.Table,
	full string,
	change model.Replacement,
) (
	string,
	error,
) {
	data, err := decodeContent(change.Content, change.Encoding)
	if err != nil {
		return "", err
	}
	target, err := writeTarget(full)
	if err != nil {
		return "", cmp.Or(requireVersion(full, change.BaseVersion), err)
	}
	release, err := locks.File(ctx, filepath.Clean(full), safepath.Canonical(target))
	if err != nil {
		return "", err
	}
	defer release()
	if err := makeParent(target, change.BaseVersion); err != nil {
		return "", err
	}
	if err := writeAtomic(target, data, change.BaseVersion); err != nil {
		return "", err
	}
	return versionOf(data), nil
}

func makeParent(
	target string,
	baseVersion string,
) error {
	if baseVersion != "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(target), dirPerm); err != nil {
		return fmt.Errorf("mkdirall: %w", err)
	}
	return nil
}

func requireVersion(
	target string,
	baseVersion string,
) error {
	if baseVersion == "" {
		return nil
	}
	current, err := diskVersion(target)
	if err != nil {
		return err
	}
	if current != baseVersion {
		return safepath.ErrDocumentChanged
	}
	return nil
}

func writeAtomic(
	full string,
	data []byte,
	baseVersion string,
) error {
	perm, err := writeMode(full)
	if err != nil {
		return err
	}
	staged, err := stage(full, data, perm)
	if err != nil {
		return cmp.Or(requireVersion(full, baseVersion), err)
	}
	if err := requireVersion(full, baseVersion); err != nil {
		return errors.Join(err, os.Remove(staged))
	}
	if err := os.Rename(staged, full); err != nil {
		return errors.Join(err, os.Remove(staged))
	}
	return nil
}

func stage(
	full string,
	data []byte,
	perm os.FileMode,
) (
	name string,
	err error,
) {
	tmp, err := os.CreateTemp(filepath.Dir(full), "."+filepath.Base(full)+".tmp-*")
	if err != nil {
		return "", err
	}
	name = tmp.Name()
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(name))
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return name, errors.Join(err, tmp.Close())
	}
	if err = tmp.Close(); err != nil {
		return name, err
	}
	return name, os.Chmod(name, perm)
}

func writeTarget(
	full string,
) (
	string,
	error,
) {
	if !isSymlink(full) {
		return full, nil
	}
	target, err := filepath.EvalSymlinks(full)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("%w: %s", safepath.ErrDanglingSymlink, full)
	}
	if err != nil {
		return "", fmt.Errorf("eval symlinks: %w", err)
	}
	return target, nil
}

func isSymlink(
	full string,
) bool {
	info, err := os.Lstat(full)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

func writeMode(
	full string,
) (
	os.FileMode,
	error,
) {
	info, err := os.Stat(full)
	if err == nil {
		return existingMode(full, info)
	}
	return filePerm, nil
}

func existingMode(
	full string,
	info os.FileInfo,
) (
	os.FileMode,
	error,
) {
	if !info.Mode().IsRegular() {
		return info.Mode().Perm(), nil
	}
	if err := requireWritable(full); err != nil {
		return 0, err
	}
	return info.Mode().Perm(), nil
}

func requireWritable(
	full string,
) error {
	f, err := os.OpenFile(filepath.Clean(full), os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	return f.Close()
}
