package tree

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func ReorderFolder(
	space string,
	id string,
	index int,
	working threadview.Working,
) asynxModels.Command[ledger.Aggregate] {
	return TreeEdit{
		Space: space,
		Name:  "reordered",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			stored, found := tree.Folder(id)
			if !found {
				return domaintree.Tree{}, fmt.Errorf("folder: reorder %s: %w", id, problem.ErrNotFound)
			}
			return tree.MoveFolder(id, stored.Parent, index, working)
		},
	}
}
