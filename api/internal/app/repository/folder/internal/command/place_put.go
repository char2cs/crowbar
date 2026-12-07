package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func PlaceThread(
	space string,
	thread domain.ThreadID,
	at folder.Placement,
	working folder.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "placed",
		apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			current, placed := tree.Placement(thread)
			if !placed {
				return tree.InsertThread(thread, at, at.Order)
			}
			if current == at {
				return tree, nil
			}
			return tree.MoveThread(thread, at, at.Order, working)
		},
	}
}
