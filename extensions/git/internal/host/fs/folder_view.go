package fs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type folderView struct {
	files Files
}

func (v folderView) ReadFile(path string) (
	content []byte,
	err error,
) {
	return v.files.ReadFile(path)
}

func (v folderView) ReadDir(path string) (
	entries []folder.Entry,
	err error,
) {
	listed, err := v.files.ReadDir(path)
	for _, entry := range listed {
		entries = append(entries, folder.Entry{Name: entry.Name, Dir: entry.Dir})
	}
	return entries, err
}

func Folder(files Files) folder.Files {
	return folderView{files: files}
}
