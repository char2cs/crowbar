package place

import (
	asynxModels "github.com/char2cs/asynx/models"

	treepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	domainrow "github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func DropThread(
	space string,
	thread domainthread.ID,
	working threadview.Working,
) asynxModels.Command[ledger.Aggregate] {
	return treepkg.Edit{
		Space: space,
		Name:  "dropped",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			if _, placed := tree.Placement(thread); !placed {
				return tree, nil
			}
			lifted, err := liftSubThreads(tree, thread, working)
			if err != nil {
				return domaintree.Tree{}, err
			}
			dropped, _, err := lifted.RemoveThread(thread, working)
			return dropped, err
		},
	}
}

func liftSubThreads(
	tree domaintree.Tree,
	thread domainthread.ID,
	working threadview.Working,
) (
	lifted domaintree.Tree,
	err error,
) {
	dropped, _ := tree.Placement(thread)
	position := positionOf(tree, thread)
	lifted = tree
	for offset, row := range subThreadRows(tree, thread) {
		child, _ := tree.Placement(domainthread.ID(row.ID))
		child.ParentThread = dropped.ParentThread
		lifted, err = lifted.MoveThread(domainthread.ID(row.ID), child, position+offset, working)
		if err != nil {
			return domaintree.Tree{}, err
		}
	}
	return lifted, nil
}

func subThreadRows(
	tree domaintree.Tree,
	thread domainthread.ID,
) (
	rows []domainrow.Row,
) {
	for _, row := range tree.Children(thread.String()) {
		if row.Kind == domainrow.Thread {
			rows = append(rows, row)
		}
	}
	return rows
}
