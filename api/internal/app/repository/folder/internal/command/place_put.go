package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func PlaceThread(
	space string,
	thread thread.ID,
	at folder.Placement,
	working threadview.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "placed",
		apply: func(
			layout tree.Tree,
		) (
			tree.Tree,
			error,
		) {
			current, placed := layout.Placement(thread)
			if !placed {
				return layout.InsertThread(thread, at, at.Order)
			}
			at = keepingParent(current, at)
			if current == at {
				return layout, nil
			}
			return layout.MoveThread(thread, at, at.Order, working)
		},
	}
}

func keepingParent(
	current folder.Placement,
	at folder.Placement,
) folder.Placement {
	if at.ParentThread == "" {
		at.ParentThread = current.ParentThread
	}
	return at
}
