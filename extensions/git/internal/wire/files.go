package wire

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
)

type Files struct {
	files entry.Files
}

func NewFiles(files entry.Files) *Files {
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
	item port.Entry,
	err error,
) {
	return f.files.Stat(path)
}
