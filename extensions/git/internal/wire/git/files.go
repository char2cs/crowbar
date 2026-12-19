package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	domainentry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
)

type Files struct {
	files domainentry.Files
}

func NewFiles(files domainentry.Files) *Files {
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
	entry file.Entry,
	err error,
) {
	return f.files.Stat(path)
}
