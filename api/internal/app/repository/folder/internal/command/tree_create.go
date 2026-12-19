package command

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func CreateFolder(
	space string,
	id string,
	parent string,
	label string,
	index int,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "created",
		apply: func(
			layout tree.Tree,
		) (
			tree.Tree,
			error,
		) {
			created, err := folder.New(id, space, folder.UserOwner(), "")
			if err != nil {
				return tree.Tree{}, err
			}
			created.Parent = parent
			created.Style.Label = label
			return layout.InsertFolder(created, index)
		},
	}
}
