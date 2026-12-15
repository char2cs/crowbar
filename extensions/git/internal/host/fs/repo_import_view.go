package fs

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type repoImportView struct {
	files Files
}

func (v repoImportView) Stat(path string) (
	found bool,
	err error,
) {
	_, err = v.files.Stat(path)
	var failure guest.Error
	if errors.As(err, &failure) && failure.Kind == guest.KindNotFound {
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

func RepoImport(files Files) repoimport.Files {
	return repoImportView{files: files}
}
