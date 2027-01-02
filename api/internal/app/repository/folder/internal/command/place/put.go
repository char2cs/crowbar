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
	return placing(space, thread, func(
		tree domaintree.Tree,
	) folder.Placement {
		current, _ := tree.Placement(thread)
		return at.KeepingParent(current)
	})
}

func Exact(
	space string,
	thread domainthread.ID,
	drop folder.Drop,
) asynxModels.Command[ledger.Aggregate] {
	return placing(space, thread, func(
		tree domaintree.Tree,
	) folder.Placement {
		if _, stands := tree.Placement(drop.At.ParentThread); !stands {
			drop.At.ParentThread = ""
		}
		drop.At.Order = tree.DropIndex(thread.String(), drop)
		return drop.At
	})
}

func placing(
	space string,
	thread domainthread.ID,
	place func(tree domaintree.Tree) folder.Placement,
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
			wanted := place(tree)
			if _, placed := tree.Placement(thread); !placed {
				return tree.InsertThread(thread, wanted, wanted.Order)
			}
			if alreadyThere(tree, thread, wanted) {
				return tree, nil
			}
			return tree.MoveThread(thread, wanted, wanted.Order)
		},
	}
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
