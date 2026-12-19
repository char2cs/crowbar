package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ThreadCreator interface {
	Create(
		ctx context.Context,
		owner extension.ID,
		spec model.ThreadSpec,
	) (
		thread.ID,
		error,
	)
}
