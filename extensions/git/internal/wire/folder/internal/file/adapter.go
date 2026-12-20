package file

import (
	"errors"
	"fmt"
	"io/fs"

	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type Adapter struct {
	files repo.Files
}

func NewFiles(files entry.Files) Adapter {
	return Adapter{files: hostfs.FolderView(files)}
}

func (f Adapter) ReadFile(path string) (
	content []byte,
	err error,
) {
	content, err = f.files.ReadFile(path)
	return content, missing(err)
}

func (f Adapter) ReadDir(path string) (
	entries []repo.Entry,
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
