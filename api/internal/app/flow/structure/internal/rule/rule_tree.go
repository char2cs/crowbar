package rule

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func OwnedAtOrAbove(
	layout tree.Tree,
	from string,
) (
	nearest domainfolder.Folder,
	found bool,
) {
	id := from
	for range len(layout.Folders()) + 1 {
		stored, known := layout.Folder(id)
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

func InheritedPath(
	layout tree.Tree,
	from string,
) string {
	id := from
	for range len(layout.Folders()) + 1 {
		stored, known := layout.Folder(id)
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
