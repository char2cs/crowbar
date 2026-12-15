package ignore

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
)

type Files struct {
	files ignore.Files
}

func NewFiles(files hostfs.Files) Files {
	return Files{files: hostfs.Ignore(files)}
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
	var failure guest.Error
	if errors.As(err, &failure) && failure.Kind == guest.KindNotFound {
		return fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	return err
}
