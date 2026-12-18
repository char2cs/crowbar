package tree

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func MoveFolder(
	space string,
	id string,
	parent string,
	index int,
	working folder.Working,
) asynxModels.Command[ledger.Aggregate] {
	return TreeEdit{
		Space: space,
		Name:  "moved",
		Apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			return tree.MoveFolder(id, parent, index, working)
		},
	}
}
