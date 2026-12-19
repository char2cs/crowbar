package fs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	repoport "github.com/char2cs/crowbar/extensions/git/internal/repoimport/port"
)

func FolderView(files Files) repo.Files {
	return view.Folder(files)
}

func IgnoreView(files Files) listing.Files {
	return view.Ignore(files)
}

func RepoImportView(files Files) repoport.Files {
	return view.RepoImport(files)
}
