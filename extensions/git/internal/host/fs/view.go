package fs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	repoimportport "github.com/char2cs/crowbar/extensions/git/internal/repoimport/port"
)

func FolderView(files entry.Files) repo.Files {
	return view.Folder(files)
}

func IgnoreView(files entry.Files) listing.Files {
	return view.Ignore(files)
}

func RepoImportView(files entry.Files) repoimportport.Files {
	return view.RepoImport(files)
}
