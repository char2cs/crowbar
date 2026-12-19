package ignore

import (
	"errors"
	"fmt"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"io/fs"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/view"
)

type Files struct {
	files ignore.Files
}

func NewFiles(files entry.Files) Files {
	return Files{files: view.Ignore(files)}
}

func (f Files) ReadFile(path string) (
	content []byte,
	err error,
) {
	content, err = f.files.ReadFile(path)
	return content, missing(err)
}

func (f Files) ReadDir(path string) (
	entries []ignore.Entry,
	err error,
) {
	entries, err = f.files.ReadDir(path)
	return entries, missing(err)
}

func missing(err error) error {
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindNotFound {
		return fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	return err
}
