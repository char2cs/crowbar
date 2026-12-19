package view

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/entry"
)

type folderView struct {
	files entry.Files
}

func (v folderView) ReadFile(path string) (
	content []byte,
	err error,
) {
	return v.files.ReadFile(path)
}

func (v folderView) ReadDir(path string) (
	entries []repo.Entry,
	err error,
) {
	listed, err := v.files.ReadDir(path)
	for _, entry := range listed {
		entries = append(entries, repo.Entry{Name: entry.Name, Dir: entry.Dir})
	}
	return entries, err
}

func Folder(files entry.Files) repo.Files {
	return folderView{files: files}
}
