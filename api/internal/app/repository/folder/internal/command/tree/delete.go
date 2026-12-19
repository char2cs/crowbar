package tree

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrOwnedFolder = problem.New(problem.Forbidden, "only the owner removes an owned folder")

func DeleteFolder(
	space string,
	id string,
	working threadview.Working,
) asynxModels.Command[ledger.Aggregate] {
	return TreeEdit{
		Space: space,
		Name:  "deleted",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			stored, found := tree.Folder(id)
			if found && !stored.Owner().IsUser() {
				return domaintree.Tree{}, fmt.Errorf("folder: delete %s: %w", id, ErrOwnedFolder)
			}
			return tree.RemoveFolder(id, working)
		},
	}
}
