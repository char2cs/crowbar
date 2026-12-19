package command

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func ReorderFolder(
	space string,
	id string,
	index int,
	working threadview.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "reordered",
		apply: func(
			layout tree.Tree,
		) (
			tree.Tree,
			error,
		) {
			stored, found := layout.Folder(id)
			if !found {
				return tree.Tree{}, fmt.Errorf("folder: reorder %s: %w", id, problem.ErrNotFound)
			}
			return layout.MoveFolder(id, stored.Parent, index, working)
		},
	}
}
