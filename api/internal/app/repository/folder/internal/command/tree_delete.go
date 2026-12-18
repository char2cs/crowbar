package command

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrOwnedFolder = problem.New(problem.Forbidden, "only the owner removes an owned folder")

func DeleteFolder(
	space string,
	id string,
	working folder.Working,
) asynxModels.Command[ledger.Aggregate] {
	return treeEdit{
		space: space,
		name:  "deleted",
		apply: func(
			tree folder.Tree,
		) (
			folder.Tree,
			error,
		) {
			stored, found := tree.Folder(id)
			if found && !stored.Owner().IsUser() {
				return folder.Tree{}, fmt.Errorf("folder: delete %s: %w", id, ErrOwnedFolder)
			}
			return tree.RemoveFolder(id, working)
		},
	}
}
