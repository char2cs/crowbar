package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Creator interface {
	Create(
		ctx context.Context,
		owner domain.ExtensionID,
		spec model.ThreadSpec,
	) (
		domain.ThreadID,
		error,
	)
}
