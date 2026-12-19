package arrange

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Moves interface {
	MoveFolder(
		ctx context.Context,
		req structure.MoveFolderRequest,
	) (
		tree domainfolder.Tree,
		err error,
	)
}
