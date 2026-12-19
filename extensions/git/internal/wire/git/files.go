package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type Files struct {
	files hostfs.Files
}

func NewFiles(files hostfs.Files) *Files {
	return &Files{files: files}
}

func (f *Files) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	return f.files.Read(path, offset, length)
}

func (f *Files) Stat(path string) (
	entry cli.Entry,
	err error,
) {
	return f.files.Stat(path)
}
