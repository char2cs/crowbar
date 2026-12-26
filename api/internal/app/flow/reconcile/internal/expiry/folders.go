package expiry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Folders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Upsert(
		ctx context.Context,
		cmd folder.Upsert,
	) (
		tree.Tree,
		error,
	)
}
