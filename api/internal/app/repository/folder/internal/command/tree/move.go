package tree

import (
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func MoveFolder(
	space string,
	id string,
	parent string,
	index int,
	working threadview.Working,
) asynxModels.Command[ledger.Aggregate] {
	return TreeEdit{
		Space: space,
		Name:  "moved",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			return tree.MoveFolder(id, parent, index, working)
		},
	}
}
