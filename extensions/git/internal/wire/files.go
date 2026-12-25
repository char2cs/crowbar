package wire

import (
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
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

func (f *Files) Linked(path string) (
	linked bool,
	err error,
) {
	entries, err := f.files.ReadDir(filepath.Dir(path))
	if problem.IsMissing(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	name := filepath.Base(path)
	return slices.ContainsFunc(entries, func(item entry.Entry) bool { return item.Name == name && !item.Dir }), nil
}

func (f *Files) Exists(path string) (
	exists bool,
	err error,
) {
	_, err = f.files.Stat(path)
	if err == nil {
		return true, nil
	}
	if problem.IsMissing(err) {
		return false, nil
	}
	return false, err
}
