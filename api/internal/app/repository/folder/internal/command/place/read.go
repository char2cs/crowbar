package place

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func ByThread(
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

func positionOf(
	layout tree.Tree,
	id thread.ID,
) int {
	at, _ := layout.Placement(id)
	return slices.IndexFunc(layout.Children(at.Parent()), func(item row.Row) bool {
		return item.ID == id.String()
	})
}
