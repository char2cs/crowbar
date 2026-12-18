package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
)

type ThreadReader interface {
	Get(
		ctx context.Context,
		id domain.ThreadID,
	) (
		threadview.ThreadInfo,
		error,
	)

	List(
		ctx context.Context,
		owner domain.ExtensionID,
		spaceID string,
		folder model.FolderKey,
	) (
		[]threadview.ThreadInfo,
		error,
	)
}
