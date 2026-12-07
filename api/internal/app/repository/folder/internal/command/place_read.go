package command

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func PlacementsOf(
	tree folder.Tree,
	ids []domain.ThreadID,
) (
	placed map[domain.ThreadID]folder.Placement,
) {
	placed = make(map[domain.ThreadID]folder.Placement, len(ids))
	for _, id := range ids {
		if at, found := tree.Placement(id); found {
			placed[id] = at
		}
	}
	return placed
}

func NearestOwnedFolder(
	tree folder.Tree,
	from string,
) (
	nearest folder.Folder,
	found bool,
) {
	id := from
	for range len(tree.Folders()) + 1 {
		stored, known := tree.Folder(id)
		if !known {
			return folder.Folder{}, false
		}
		if !stored.Owner().IsUser() {
			return stored, true
		}
		id = stored.Parent
	}
	return folder.Folder{}, false
}
