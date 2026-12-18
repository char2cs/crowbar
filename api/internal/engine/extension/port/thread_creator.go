package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
)

type ThreadCreator interface {
	Create(
		ctx context.Context,
		owner domain.ExtensionID,
		spec threadview.ThreadSpec,
	) (
		domain.ThreadID,
		error,
	)
}
