package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Owners interface {
	Upsert(
		ctx context.Context,
		cmd OwnerUpsert,
	) (
		domainfolder.Tree,
		error,
	)
	Remove(
		ctx context.Context,
		cmd OwnerRemove,
	) (
		domainfolder.Tree,
		error,
	)
}
