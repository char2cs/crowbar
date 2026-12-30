package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Edits interface {
	MarkRemoving(
		ctx context.Context,
		space string,
		id string,
	) (
		tree.Tree,
		error,
	)
	Lift(
		ctx context.Context,
		space string,
		id string,
		kept []thread.ID,
	) (
		tree.Tree,
		error,
	)
	RemoveSubtree(
		ctx context.Context,
		space string,
		id string,
		doomed []thread.ID,
	) (
		tree.Tree,
		error,
	)
}
