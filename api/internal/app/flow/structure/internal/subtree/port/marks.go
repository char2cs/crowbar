package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Marks interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	MarkRemoving(
		ctx context.Context,
		space string,
		id string,
	) (
		tree.Tree,
		error,
	)
	UnmarkRemoving(
		ctx context.Context,
		space string,
		id string,
	) (
		tree.Tree,
		error,
	)
}
