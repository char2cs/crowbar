package command

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func RowsWithoutThread(
	tree folder.Tree,
	known []domain.ThreadID,
) []domain.ThreadID {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(tree.Placements())), func(row domain.ThreadID) bool {
		return slices.Contains(known, row)
	})
}
