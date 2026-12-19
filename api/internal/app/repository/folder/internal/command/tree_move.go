package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func MoveFolder(
	space string,
	id string,
	parent string,
	index int,
	working threadview.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "moved",
		apply: func(
			layout tree.Tree,
		) (
			tree.Tree,
			error,
		) {
			return layout.MoveFolder(id, parent, index, working)
		},
	}
}
