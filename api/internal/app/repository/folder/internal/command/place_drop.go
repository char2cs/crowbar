package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func DropThread(
	space string,
	member thread.ID,
	working threadview.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "dropped",
		apply: func(
			layout tree.Tree,
		) (
			tree.Tree,
			error,
		) {
			if _, placed := layout.Placement(member); !placed {
				return layout, nil
			}
			lifted, err := liftSubThreads(layout, member, working)
			if err != nil {
				return tree.Tree{}, err
			}
			dropped, _, err := lifted.RemoveThread(member, working)
			return dropped, err
		},
	}
}

func liftSubThreads(
	layout tree.Tree,
	member thread.ID,
	working threadview.Working,
) (
	lifted tree.Tree,
	err error,
) {
	dropped, _ := layout.Placement(member)
	lifted = layout
	for offset, item := range subThreadRows(layout, member) {
		child, _ := layout.Placement(thread.ID(item.ID))
		child.ParentThread = dropped.ParentThread
		lifted, err = lifted.MoveThread(thread.ID(item.ID), child, dropped.Order+offset, working)
		if err != nil {
			return tree.Tree{}, err
		}
	}
	return lifted, nil
}

func subThreadRows(
	layout tree.Tree,
	member thread.ID,
) (
	rows []row.Row,
) {
	for _, item := range layout.Children(member.String()) {
		if item.Kind == row.Thread {
			rows = append(rows, item)
		}
	}
	return rows
}
