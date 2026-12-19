package command

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func RowsWithoutThread(
	layout tree.Tree,
	known []thread.ID,
) []thread.ID {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(layout.Placements())), func(row thread.ID) bool {
		return slices.Contains(known, row)
	})
}
