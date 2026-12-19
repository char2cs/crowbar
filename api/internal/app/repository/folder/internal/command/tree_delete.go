package command

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrOwnedFolder = problem.New(problem.Forbidden, "only the owner removes an owned folder")

func DeleteFolder(
	space string,
	id string,
	working threadview.Working,
) asynxModels.Command[store.Aggregate] {
	return treeEdit{
		space: space,
		name:  "deleted",
		apply: func(
			layout tree.Tree,
		) (
			tree.Tree,
			error,
		) {
			stored, found := layout.Folder(id)
			if found && !stored.Owner().IsUser() {
				return tree.Tree{}, fmt.Errorf("folder: delete %s: %w", id, ErrOwnedFolder)
			}
			return layout.RemoveFolder(id, working)
		},
	}
}
