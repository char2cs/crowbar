package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type OperationStarter interface {
	Start(
		ctx context.Context,
		owner domain.ExtensionID,
		space string,
		kind operation.Kind,
		label string,
		folder model.FolderKey,
		thread domain.ThreadID,
		origin domain.Origin,
	) (
		string,
		error,
	)
}
