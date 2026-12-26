package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
)

type Reader interface {
	Get(
		ctx context.Context,
		id thread.ID,
	) (
		threadview.ThreadInfo,
		error,
	)

	List(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		folder model.FolderKey,
	) (
		[]threadview.ThreadInfo,
		error,
	)
}
