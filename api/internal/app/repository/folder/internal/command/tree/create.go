package tree

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func CreateFolder(
	space string,
	id string,
	parent string,
	label string,
	index int,
) asynxModels.Command[ledger.Aggregate] {
	return TreeEdit{
		Space: space,
		Name:  "created",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			created, err := folder.New(id, space, folder.UserOwner(), "")
			if err != nil {
				return domaintree.Tree{}, err
			}
			created.Parent = parent
			created.Style.Label = label
			return tree.InsertFolder(created, index)
		},
	}
}
