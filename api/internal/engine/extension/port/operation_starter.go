package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type OperationStarter interface {
	Start(
		ctx context.Context,
		owner extension.ID,
		space string,
		kind operation.Kind,
		label string,
		folder model.FolderKey,
		thread thread.ID,
		origin origin.Origin,
	) (
		string,
		error,
	)
}
