package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func DropThread(
	space string,
	thread domain.ThreadID,
	working folder.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "dropped",
		apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			if _, placed := tree.Placement(thread); !placed {
				return tree, nil
			}
			dropped, _, err := tree.RemoveThread(thread, working)
			return dropped, err
		},
	}
}
