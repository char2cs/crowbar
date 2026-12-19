package view

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type repoImportView struct {
	files entry.Files
}

func (v repoImportView) Stat(path string) (
	found bool,
	err error,
) {
	_, err = v.files.Stat(path)
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindNotFound {
		return false, nil
	}
	return err == nil, err
}

func (v repoImportView) Read(path string) (
	content []byte,
	err error,
) {
	return v.files.ReadFile(path)
}

func RepoImport(files entry.Files) repoimport.Files {
	return repoImportView{files: files}
}
