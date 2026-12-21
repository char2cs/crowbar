package arrangement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Moves interface {
	MoveFolder(
		ctx context.Context,
		req structure.MoveFolderRequest,
	) (
		tree tree.Tree,
		err error,
	)
}
