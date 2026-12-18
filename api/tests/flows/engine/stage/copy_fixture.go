package stage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

var ErrUnsupportedEntry = errors.New("engine: fixture entry is neither a file nor a directory")

func CopyFixture(
	src string,
	dst string,
) (
	err error,
) {
	source, err := os.OpenRoot(src)
	if err != nil {
		return fmt.Errorf("copy fixture %s: %w", src, err)
	}
	defer func() { err = errors.Join(err, source.Close()) }()
	if err = os.MkdirAll(dst, sandbox.DirMode); err != nil {
		return fmt.Errorf("copy fixture %s: %w", src, err)
	}
	target, err := os.OpenRoot(dst)
	if err != nil {
		return fmt.Errorf("copy fixture %s: %w", src, err)
	}
	defer func() { err = errors.Join(err, target.Close()) }()
	walkErr := fs.WalkDir(source.FS(), ".", entryCopier(source.FS(), target))
	if walkErr != nil {
		return fmt.Errorf("copy fixture %s: %w", src, walkErr)
	}
	return nil
}

func entryCopier(
	source fs.FS,
	target *os.Root,
) fs.WalkDirFunc {
	return func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		return copyEntry(source, target, path, entry)
	}
}

func copyEntry(
	source fs.FS,
	target *os.Root,
	path string,
	entry fs.DirEntry,
) error {
	if entry.IsDir() {
		return target.MkdirAll(path, sandbox.DirMode)
	}
	if !entry.Type().IsRegular() {
		return fmt.Errorf("%s: %w", path, ErrUnsupportedEntry)
	}
	info, err := entry.Info()
	if err != nil {
		return err
	}
	body, err := fs.ReadFile(source, path)
	if err != nil {
		return err
	}
	return target.WriteFile(path, body, info.Mode().Perm())
}
