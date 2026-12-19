package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func RenameFolder(
	space string,
	id string,
	label string,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "renamed",
		apply: func(
			layout tree.Tree,
		) (
			tree.Tree,
			error,
		) {
			return layout.Rename(id, label)
		},
	}
}
