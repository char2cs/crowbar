package command

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func FolderByPath(
	layout tree.Tree,
	path string,
) (
	found folder.Folder,
	ok bool,
) {
	if path == "" {
		return folder.Folder{}, false
	}
	for _, candidate := range layout.Folders() {
		if candidate.Path == path {
			return candidate, true
		}
	}
	return folder.Folder{}, false
}
