package tree

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func RenameFolder(
	space string,
	id string,
	label string,
) asynxModels.Command[ledger.Aggregate] {
	return TreeEdit{
		Space: space,
		Name:  "renamed",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			return tree.Rename(id, label)
		},
	}
}
