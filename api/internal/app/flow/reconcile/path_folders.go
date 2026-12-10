package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type PathFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Detach(
		ctx context.Context,
		space string,
		id string,
	) (
		domainfolder.Tree,
		error,
	)
}
