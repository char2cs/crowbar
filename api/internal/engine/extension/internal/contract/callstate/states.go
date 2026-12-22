package callstate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type States interface {
	Writes(
		ctx context.Context,
	) (
		writes keyed.Writer,
	)

	OpenOperation(
		ctx context.Context,
	) (
		id string,
	)

	TakeOperations(
		ctx context.Context,
	) (
		ids []string,
	)

	HoldOpen(
		ctx context.Context,
	) (
		release func(),
	)

	RecordOperation(
		ctx context.Context,
		id string,
	)

	InPrepare(
		ctx context.Context,
	) bool

	CreatedThread(
		ctx context.Context,
		id thread.ID,
	) bool

	RecordThread(
		ctx context.Context,
		id thread.ID,
	)

	CreatedFolder(
		ctx context.Context,
		key model.FolderKey,
	) bool

	RecordFolder(
		ctx context.Context,
		key model.FolderKey,
	)

	NextOrdinal(
		ctx context.Context,
	) (
		ordinal int,
	)
}
