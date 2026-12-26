package view

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

type ignoreView struct {
	files entry.Files
}

func (v ignoreView) ReadFile(path string) (
	content []byte,
	err error,
) {
	return v.files.ReadFile(path)
}

func (v ignoreView) Exists(path string) (
	exists bool,
	err error,
) {
	_, err = v.files.Stat(path)
	return err == nil, err
}

func Ignore(files entry.Files) listing.Files {
	return ignoreView{files: files}
}
