package relocation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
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
	CancelMove(
		ctx context.Context,
		id string,
		reason string,
	) error
	CallBack(
		ctx context.Context,
		id string,
		failed ledgermove.Move,
	) error
}
