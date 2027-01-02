package ordering

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Folders interface {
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
