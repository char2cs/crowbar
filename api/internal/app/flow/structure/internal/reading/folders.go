package reading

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
	Above(
		ctx context.Context,
		space string,
		id string,
	) (
		tree.Tree,
		error,
	)
}
