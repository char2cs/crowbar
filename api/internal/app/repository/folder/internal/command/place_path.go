package command

import "github.com/char2cs/crowbar/api/internal/domain/folder"

func FolderByPath(
	tree folder.Tree,
	path string,
) (
	found folder.Folder,
	ok bool,
) {
	if path == "" {
		return folder.Folder{}, false
	}
	for _, candidate := range tree.Folders() {
		if candidate.Path == path {
			return candidate, true
		}
	}
	return folder.Folder{}, false
}
