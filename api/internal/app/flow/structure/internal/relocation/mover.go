package relocation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Mover interface {
	MoveFolder(
		ctx context.Context,
		req request.MoveFolder,
	) (
		layout tree.Tree,
		err error,
	)
	MoveThread(
		ctx context.Context,
		req request.MoveThread,
	) error
	BringCompanions(
		ctx context.Context,
		req request.BringCompanions,
	) error
}
