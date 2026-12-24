package place

import (
	asynxModels "github.com/char2cs/asynx/models"

	treepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func Thread(
	space string,
	thread domainthread.ID,
	at folder.Placement,
	working threadview.Working,
) asynxModels.Command[ledger.Aggregate] {
	return placing(space, thread, at, working, keepingParent)
}

func Exact(
	space string,
	thread domainthread.ID,
	at folder.Placement,
	working threadview.Working,
) asynxModels.Command[ledger.Aggregate] {
	return placing(space, thread, at, working, asAsked)
}

func placing(
	space string,
	thread domainthread.ID,
	at folder.Placement,
	working threadview.Working,
	parented func(current folder.Placement, at folder.Placement) folder.Placement,
) asynxModels.Command[ledger.Aggregate] {
	return treepkg.Edit{
		Space: space,
		Name:  "placed",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			current, placed := tree.Placement(thread)
			if !placed {
				return tree.InsertThread(thread, at, at.Order)
			}
			wanted := parented(current, at)
			if alreadyThere(tree, thread, wanted) {
				return tree, nil
			}
			return tree.MoveThread(thread, wanted, wanted.Order, working)
		},
	}
}

func asAsked(
	_ folder.Placement,
	at folder.Placement,
) folder.Placement {
	return at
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

func alreadyThere(
	tree domaintree.Tree,
	thread domainthread.ID,
	at folder.Placement,
) bool {
	current, _ := tree.Placement(thread)
	position := positionOf(tree, thread)
	if at.Order == folder.NoPosition {
		return current.Folder == at.Folder && current.ParentThread == at.ParentThread && position == 0
	}
	return current == at && position == at.Order
}
