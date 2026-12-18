package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ThreadReader interface {
	Get(
		ctx context.Context,
		id domain.ThreadID,
	) (
		model.ThreadInfo,
		error,
	)

	List(
		ctx context.Context,
		owner domain.ExtensionID,
		spaceID string,
		folder model.FolderKey,
	) (
		[]model.ThreadInfo,
		error,
	)
}
