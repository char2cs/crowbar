package fs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

func FolderView(files Files) repo.Files {
	return view.Folder(files)
}

func IgnoreView(files Files) ignore.Files {
	return view.Ignore(files)
}

func RepoImportView(files Files) repoimport.Files {
	return view.RepoImport(files)
}
