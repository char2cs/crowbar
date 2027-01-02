package arrangement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Orders interface {
	ReorderFolder(
		ctx context.Context,
		req structure.ReorderFolderRequest,
	) (
		tree tree.Tree,
		err error,
	)
}
