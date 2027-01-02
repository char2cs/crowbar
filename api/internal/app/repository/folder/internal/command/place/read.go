package place

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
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
