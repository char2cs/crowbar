package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func MoveFolder(
	space string,
	id string,
	parent string,
	index int,
	working folder.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "moved",
		apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			return tree.MoveFolder(id, parent, index, working)
		},
	}
}
