package content

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

const (
	dirPerm  os.FileMode = 0o700
	filePerm os.FileMode = 0o600
)

func Write(
	repoPath string,
	filePath string,
	content string,
	encoding string,
) error {
	data, err := decodeContent(content, encoding)
	if err != nil {
		return fmt.Errorf("content: write %s: %w", filePath, err)
	}
	full, err := safepath.Resolve(repoPath, filePath)
	if err != nil {
		return fmt.Errorf("content: write %s: %w", filePath, err)
	}
	if err := writeFile(full, data); err != nil {
		return fmt.Errorf("content: write %s: %w", filePath, err)
	}
	return nil
}

func WriteAbs(
	abs string,
	content string,
	encoding string,
) error {
	if err := requireAbs(abs); err != nil {
		return fmt.Errorf("content: write %s: %w", abs, err)
	}
	data, err := decodeContent(content, encoding)
	if err != nil {
		return fmt.Errorf("content: write %s: %w", abs, err)
	}
	if err := writeFile(abs, data); err != nil {
		return fmt.Errorf("content: write %s: %w", abs, err)
	}
	return nil
}

func writeFile(
	full string,
	data []byte,
) error {
	if err := os.MkdirAll(filepath.Dir(full), dirPerm); err != nil {
		return fmt.Errorf("mkdirall: %w", err)
	}
	return writeAtomic(full, data)
}

func writeAtomic(
	full string,
	data []byte,
) (err error) {
	if isSymlink(full) {
		return writeThrough(full, data)
	}
	perm, err := writeMode(full)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), "."+filepath.Base(full)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmpName))
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return errors.Join(err, tmp.Close())
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(tmpName, perm); err != nil {
		return err
	}
	return os.Rename(tmpName, full)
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

func writeThrough(
	link string,
	data []byte,
) error {
	f, err := os.OpenFile(filepath.Clean(link), os.O_WRONLY|os.O_TRUNC, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s", safepath.ErrDanglingSymlink, link)
	}
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}
