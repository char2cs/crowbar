package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type LapseFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Upsert(
		ctx context.Context,
		cmd folder.OwnerUpsert,
	) (
		tree.Tree,
		error,
	)
}
