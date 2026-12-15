package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/hosterr"
)

type Files struct {
	files folder.Files
}

func NewFiles(files hostfs.Files) Files {
	return Files{files: hostfs.Folder(files)}
}

func (f Files) ReadFile(path string) (
	content []byte,
	err error,
) {
	content, err = f.files.ReadFile(path)
	return content, hosterr.Missing(err)
}

func (f Files) ReadDir(path string) (
	entries []folder.Entry,
	err error,
) {
	entries, err = f.files.ReadDir(path)
	return entries, hosterr.Missing(err)
}
