package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnsupportedEntry = problem.New(problem.InvalidArgument, "realcopy: the store holds an entry that is neither a directory nor a regular file")

func cloneStore(
	ctx context.Context,
	source string,
	dest string,
) (
	err error,
) {
	from, err := os.OpenRoot(source)
	if err != nil {
		return fmt.Errorf("realcopy: open %s: %w", source, err)
	}
	defer func() { err = errors.Join(err, from.Close()) }()
	to, err := os.OpenRoot(dest)
	if err != nil {
		return fmt.Errorf("realcopy: open %s: %w", dest, err)
	}
	defer func() { err = errors.Join(err, to.Close()) }()
	return fs.WalkDir(from.FS(), ".", func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return cloneEntry(from, to, path, entry)
	})
}

func cloneEntry(
	from *os.Root,
	to *os.Root,
	path string,
	entry fs.DirEntry,
) error {
	if entry.IsDir() {
		return mkdirAll(to, path)
	}
	if !entry.Type().IsRegular() {
		return fmt.Errorf("realcopy: %s: %w", path, ErrUnsupportedEntry)
	}
	data, err := from.ReadFile(path)
	if err != nil {
		return fmt.Errorf("realcopy: read %s: %w", path, err)
	}
	if err := to.WriteFile(path, data, database.FileMode); err != nil {
		return fmt.Errorf("realcopy: write %s: %w", path, err)
	}
	return nil
}

func mkdirAll(
	root *os.Root,
	path string,
) error {
	if path == "." {
		return nil
	}
	return root.MkdirAll(path, database.DirMode)
}
