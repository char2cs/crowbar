package ignore

import (
	"errors"
	"fmt"
	"io/fs"

	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type files struct {
	source listing.Files
}

func NewFiles(source entry.Files) listing.Files {
	return files{source: hostfs.IgnoreView(source)}
}

func (f files) ReadFile(path string) (
	content []byte,
	err error,
) {
	content, err = f.source.ReadFile(path)
	return content, missing(err)
}

func (f files) Exists(path string) (
	exists bool,
	err error,
) {
	exists, err = f.source.Exists(path)
	err = missing(err)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return exists, err
}

func missing(err error) error {
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindNotFound {
		return fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	return err
}
