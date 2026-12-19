package folder

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type Files struct {
	files folder.Files
}

func NewFiles(files hostfs.Files) Files {
	return Files{files: hostfs.FolderView(files)}
}

func (f Files) ReadFile(path string) (
	content []byte,
	err error,
) {
	content, err = f.files.ReadFile(path)
	return content, missing(err)
}

func (f Files) ReadDir(path string) (
	entries []folder.Entry,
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
