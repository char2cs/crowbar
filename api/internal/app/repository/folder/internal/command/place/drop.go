package place

import (
	asynxModels "github.com/char2cs/asynx/models"

	treepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func DropThread(
	space string,
	thread domain.ThreadID,
	working folder.Working,
) asynxModels.Command[ledger.Aggregate] {
	return treepkg.TreeEdit{
		Space: space,
		Name:  "dropped",
		Apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			if _, placed := tree.Placement(thread); !placed {
				return tree, nil
			}
			lifted, err := liftSubThreads(tree, thread, working)
			if err != nil {
				return folder.Tree{}, err
			}
			dropped, _, err := lifted.RemoveThread(thread, working)
			return dropped, err
		},
	}
}

func liftSubThreads(
	tree folder.Tree,
	thread domain.ThreadID,
	working folder.Working,
) (
	lifted folder.Tree,
	err error,
) {
	dropped, _ := tree.Placement(thread)
	lifted = tree
	for offset, row := range subThreadRows(tree, thread) {
		child, _ := tree.Placement(domain.ThreadID(row.ID))
		child.ParentThread = dropped.ParentThread
		lifted, err = lifted.MoveThread(domain.ThreadID(row.ID), child, dropped.Order+offset, working)
		if err != nil {
			return folder.Tree{}, err
		}
	}
	return lifted, nil
}

func subThreadRows(
	tree folder.Tree,
	thread domain.ThreadID,
) (
	rows []folder.Row,
) {
	for _, row := range tree.Children(thread.String()) {
		if row.Kind == folder.RowThread {
			rows = append(rows, row)
		}
	}
	return rows
}
