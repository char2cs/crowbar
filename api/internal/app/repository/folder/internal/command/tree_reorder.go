package command

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func ReorderFolder(
	space string,
	id string,
	index int,
	working folder.Working,
) asynxModels.Command[ledger.Aggregate] {
	return treeEdit{
		space: space,
		name:  "reordered",
		apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			stored, found := tree.Folder(id)
			if !found {
				return folder.Tree{}, fmt.Errorf("folder: reorder %s: %w", id, problem.ErrNotFound)
			}
			return tree.MoveFolder(id, stored.Parent, index, working)
		},
	}
}
