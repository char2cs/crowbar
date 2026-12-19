package command

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func PlacementsOf(
	layout tree.Tree,
	ids []thread.ID,
) (
	placed map[thread.ID]folder.Placement,
) {
	placed = make(map[thread.ID]folder.Placement, len(ids))
	for _, id := range ids {
		if at, found := layout.Placement(id); found {
			placed[id] = at
		}
	}
	return placed
}

func NearestOwnedFolder(
	layout tree.Tree,
	from string,
) (
	nearest folder.Folder,
	found bool,
) {
	id := from
	for range len(layout.Folders()) + 1 {
		stored, known := layout.Folder(id)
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
