package tree

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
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
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			return tree.Rename(id, label)
		},
	}
}
