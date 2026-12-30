package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Edits interface {
	Lift(
		ctx context.Context,
		space string,
		id string,
		kept []thread.ID,
		was tree.Tree,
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
