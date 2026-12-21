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

func (f files) ReadDir(path string) (
	entries []listing.Entry,
	err error,
) {
	entries, err = f.source.ReadDir(path)
	return entries, missing(err)
}

func missing(err error) error {
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindNotFound {
		return fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	return err
}
