package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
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
		domainfolder.Tree,
		error,
	)
}
