package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Arranger interface {
	Move(
		ctx context.Context,
		space string,
		id string,
		parent string,
		index int,
		working threadview.Working,
	) (
		tree.Tree,
		error,
	)
	Reorder(
		ctx context.Context,
		space string,
		id string,
		index int,
		working threadview.Working,
	) (
		tree.Tree,
		error,
	)
}
