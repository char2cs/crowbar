package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ThreadReader interface {
	Get(
		ctx context.Context,
		id thread.ID,
	) (
		model.ThreadInfo,
		error,
	)

	List(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		folder model.FolderKey,
	) (
		[]model.ThreadInfo,
		error,
	)
}
