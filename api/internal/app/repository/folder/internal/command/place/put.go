package place

import (
	asynxModels "github.com/char2cs/asynx/models"

	treepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func PlaceThread(
	space string,
	thread domain.ThreadID,
	at folder.Placement,
	working folder.Working,
) asynxModels.Command[ledger.Aggregate] {
	return treepkg.TreeEdit{
		Space: space,
		Name:  "placed",
		Apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			current, placed := tree.Placement(thread)
			if !placed {
				return tree.InsertThread(thread, at, at.Order)
			}
			at = keepingParent(current, at)
			if current == at {
				return tree, nil
			}
			return tree.MoveThread(thread, at, at.Order, working)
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
