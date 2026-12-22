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

func (v ignoreView) ReadDir(path string) (
	entries []listing.Entry,
	err error,
) {
	listed, err := v.files.ReadDir(path)
	for _, listed := range listed {
		entries = append(entries, listing.Entry{Name: listed.Name, Dir: listed.Dir})
	}
	return entries, err
}

func Ignore(files entry.Files) listing.Files {
	return ignoreView{files: files}
}
