package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type DeleteFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Delete(
		ctx context.Context,
		space string,
		id string,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
}
