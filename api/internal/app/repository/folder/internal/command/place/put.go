package place

import (
	asynxModels "github.com/char2cs/asynx/models"

	treepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func Thread(
	space string,
	thread domainthread.ID,
	at folder.Placement,
) asynxModels.Command[ledger.Aggregate] {
	return placing(space, thread, at, keepingParent)
}

func Exact(
	space string,
	thread domainthread.ID,
	at folder.Placement,
) asynxModels.Command[ledger.Aggregate] {
	return placing(space, thread, at, asAsked)
}

func placing(
	space string,
	thread domainthread.ID,
	at folder.Placement,
	parented func(current, at folder.Placement) folder.Placement,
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
			return tree.MoveThread(thread, wanted, wanted.Order)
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
	return at.KeepingParent(current)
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
