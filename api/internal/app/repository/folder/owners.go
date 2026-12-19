package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Owners interface {
	Upsert(
		ctx context.Context,
		cmd OwnerUpsert,
	) (
		tree.Tree,
		error,
	)
	Remove(
		ctx context.Context,
		cmd OwnerRemove,
	) (
		tree.Tree,
		error,
	)
}
