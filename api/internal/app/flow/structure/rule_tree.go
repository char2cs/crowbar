package structure

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func ownedAtOrAbove(
	tree tree.Tree,
	from string,
) (
	nearest domainfolder.Folder,
	found bool,
) {
	id := from
	for range len(tree.Folders()) + 1 {
		stored, known := tree.Folder(id)
		if !known {
			return domainfolder.Folder{}, false
		}
		if !stored.Owner().IsUser() {
			return stored, true
		}
		id = stored.Parent
	}
	return domainfolder.Folder{}, false
}

func inheritedPath(
	tree tree.Tree,
	from string,
) string {
	id := from
	for range len(tree.Folders()) + 1 {
		stored, known := tree.Folder(id)
		if !known {
			return ""
		}
		if stored.Path != "" {
			return stored.Path
		}
		id = stored.Parent
	}
	return ""
}
