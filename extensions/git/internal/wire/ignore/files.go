package ignore

import (
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/hosterr"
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
	return content, hosterr.Missing(err)
}

func (f Files) ReadDir(path string) (
	entries []ignore.Entry,
	err error,
) {
	entries, err = f.files.ReadDir(path)
	return entries, hosterr.Missing(err)
}
